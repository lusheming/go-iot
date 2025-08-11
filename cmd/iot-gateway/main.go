package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-iot/internal/adapters/protocol/coapserver"
	"go-iot/internal/adapters/protocol/httpserver"
	"go-iot/internal/adapters/protocol/mqttserver"
	"go-iot/internal/adapters/storage/memory"
	"go-iot/internal/app/admin"
	"go-iot/internal/app/auth"
	"go-iot/internal/app/ingress"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"

	ruleslocal "go-iot/internal/adapters/rules/local"
	shadowredis "go-iot/internal/adapters/shadow/redis"
	tsck "go-iot/internal/adapters/timeseries/clickhouse"
)

// main 函数是 IoT 网关的主入口点
//
// 应用架构采用六边形架构（Ports & Adapters），主要组件包括：
// 1. 协议适配器：HTTP/WebSocket/MQTT/CoAP/LwM2M 多协议接入
// 2. 消息总线：内存/Kafka/Pulsar 可插拔消息中间件
// 3. 业务服务：数据接入服务、管理后台服务
// 4. 存储适配器：Redis影子存储、ClickHouse时序存储、内存存储
// 5. 辅助组件：规则引擎、认证服务、审计日志
//
// 启动流程：
// 1. 加载配置和初始化日志
// 2. 构建消息总线
// 3. 初始化可选存储组件（Redis、ClickHouse）
// 4. 创建业务服务（数据接入、管理后台）
// 5. 启动协议服务器
// 6. 等待停止信号并优雅关闭
func main() {
	// === 1. 配置和日志初始化 ===
	cfg := config.Load()
	log := logger.New(cfg.Env)
	log.Info("starting iot gateway", logger.Fields{
		"env":            cfg.Env,             // 运行环境（dev/prod）
		"http_addr":      cfg.HTTPAddr,        // HTTP服务监听地址
		"ws_path":        cfg.WSPath,          // WebSocket路径
		"mqtt_addr":      cfg.MQTTAddr,        // MQTT服务监听地址
		"coap_addr":      cfg.CoAPAddr,        // CoAP服务监听地址
		"bus":            cfg.BusType,         // 消息总线类型
		"kafka_group":    cfg.KafkaGroup,      // Kafka消费者组
		"auth_token_set": cfg.AuthToken != "", // 是否设置了认证令牌
	})

	// === 2. 上下文管理 ===
	// 创建可取消的上下文，用于优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// === 3. 消息总线初始化 ===
	// 根据配置创建对应的消息总线实现（内存/Kafka/Pulsar）
	bus := buildBus(cfg, log)

	// 订阅数据接入主题，用于调试和监控
	_, _ = bus.Subscribe(ctx, cfg.IngestTopic, func(m ports.Message) {
		log.Debug("ingested message", logger.Fields{
			"deviceId": m.DeviceID,     // 设备ID
			"topic":    m.Topic,        // 消息主题
			"size":     len(m.Payload), // 消息大小
		})
	})

	// === 4. 可选存储组件初始化 ===

	// 设备影子存储：用于存储设备的 reported 和 desired 状态
	var shadow ports.DeviceShadowStore
	if cfg.RedisAddr != "" {
		shadow = shadowredis.New(cfg.RedisAddr)
		log.Info("device shadow store initialized", logger.Fields{"type": "redis"})
	} else {
		log.Info("device shadow store disabled", nil)
	}

	// 规则引擎：处理设备数据的业务规则
	var rules ports.RuleEngine
	rules = ruleslocal.New(log)
	log.Info("rule engine initialized", logger.Fields{"type": "local"})

	// 时序数据存储：用于存储设备历史数据
	var ts ports.TimeSeriesSink
	if cfg.CHAddr != "" {
		if sink, err := tsck.New(cfg.CHAddr, cfg.CHUser, cfg.CHPass, cfg.CHDB); err == nil {
			ts = sink
			log.Info("timeseries sink initialized", logger.Fields{"type": "clickhouse"})
		} else {
			log.Warn("clickhouse init failed", logger.Fields{"err": err})
		}
	} else {
		log.Info("timeseries sink disabled", nil)
	}

	// === 5. 管理后台组件初始化 ===

	// 内存存储组件（用于演示，生产环境应替换为数据库）
	userStore := memory.NewUserStore()     // 用户存储，包含默认用户
	deviceStore := memory.NewDeviceStore() // 设备存储，包含示例设备
	auditStore := memory.NewAuditStore()   // 审计日志存储

	// JWT认证服务，用于生成和验证用户令牌
	jwtService := auth.NewJWTService("", 24*time.Hour) // 空密钥将自动生成，24小时过期

	// === 6. 业务服务初始化 ===

	// 数据接入服务：处理设备上报数据的核心业务逻辑
	// 包括：消息发布、影子更新、规则触发、时序写入
	ing := ingress.NewService(log, bus, cfg, shadow, rules, ts)

	// 管理后台服务：提供用户管理、设备管理、权限控制等功能
	// 包括：JWT认证、RBAC权限、多租户支持、审计日志
	adminSvc := admin.NewService(log, jwtService, userStore, deviceStore, shadow, auditStore, ing)

	// === 7. 协议服务器初始化 ===

	// HTTP/WebSocket 服务器：提供REST API和WebSocket接入
	httpSrv := httpserver.New(log, cfg, ing, adminSvc)

	// MQTT 服务器：提供MQTT协议设备接入
	mqttSrv := mqttserver.New(log, cfg, ing)

	// CoAP 服务器：提供CoAP协议设备接入
	coapSrv := coapserver.New(log, cfg, ing)

	// === 8. 启动所有服务 ===

	// 启动HTTP服务器（包含WebSocket和管理API）
	go func() {
		log.Info("starting http server", logger.Fields{"addr": cfg.HTTPAddr})
		if err := httpSrv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("http server start failed", logger.Fields{"err": err})
		}
	}()

	// 启动MQTT服务器
	log.Info("starting mqtt server", logger.Fields{"addr": cfg.MQTTAddr})
	if err := mqttSrv.Start(); err != nil {
		log.Fatal("mqtt server start failed", logger.Fields{"err": err})
	}

	// 启动CoAP服务器
	log.Info("starting coap server", logger.Fields{"addr": cfg.CoAPAddr})
	_ = coapSrv.Start()

	// === 9. 等待停止信号 ===

	log.Info("iot gateway started successfully", nil)
	log.Info("管理界面访问地址: http://localhost:3000 (用户名: admin, 密码: admin123)", nil)

	// 监听系统停止信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	log.Info("shutting down ...", nil)

	// === 10. 优雅关闭 ===

	// 设置关闭超时时间
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// 按顺序关闭所有服务
	log.Info("stopping http server", nil)
	_ = httpSrv.Stop(shutdownCtx)

	log.Info("stopping mqtt server", nil)
	_ = mqttSrv.Stop(shutdownCtx)

	log.Info("stopping coap server", nil)
	_ = coapSrv.Stop(shutdownCtx)

	// 取消所有上下文
	cancel()

	log.Info("iot gateway stopped gracefully", nil)
}
