// Package ingress 提供设备数据接入服务
//
// 此包实现了IoT平台的核心数据接入逻辑，负责处理来自各种协议的设备数据。
// 主要功能包括：
// 1. 统一的消息处理接口
// 2. 设备认证和授权
// 3. 消息路由和分发
// 4. 设备影子状态管理
// 5. 规则引擎触发
// 6. 时序数据存储
// 7. 下行命令处理
//
// 架构设计：
// - 采用六边形架构，通过接口与外部组件解耦
// - 支持可选依赖注入，组件可按需启用
// - 异步处理非关键路径，提高响应性能
// - 统一错误处理和日志记录
package ingress

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

// Message 设备上报消息的统一结构
//
// 这是系统内部传递设备数据的标准格式，所有协议适配器
// 都需要将原始数据转换为此格式。
type Message = ports.Message

// Service 数据接入服务
//
// 这是整个数据接入流程的核心服务，聚合了所有必要的依赖：
// - 消息总线：用于消息分发和解耦
// - 设备影子：维护设备状态
// - 规则引擎：处理业务规则
// - 时序存储：存储历史数据
//
// 设计原则：
// 1. 单一职责：专注于数据接入逻辑
// 2. 依赖倒置：通过接口依赖外部组件
// 3. 开闭原则：易于扩展新功能
// 4. 异步优先：非关键路径异步处理
type Service struct {
	log *logger.Logger   // 结构化日志记录器
	bus ports.MessageBus // 消息总线，用于消息分发
	cfg config.Config    // 应用配置信息

	// 可选依赖组件，支持按需注入
	shadow ports.DeviceShadowStore // 设备影子存储，可选
	rules  ports.RuleEngine        // 规则引擎，可选
	ts     ports.TimeSeriesSink    // 时序数据存储，可选
}

// NewService 创建数据接入服务实例
//
// 通过依赖注入的方式创建服务，支持可选组件。
// 如果某个组件为nil，相关功能将被跳过。
//
// 参数:
//
//	log: 日志记录器，必需
//	bus: 消息总线，必需
//	cfg: 应用配置，必需
//	shadow: 设备影子存储，可选
//	rules: 规则引擎，可选
//	ts: 时序数据存储，可选
//
// 返回:
//
//	*Service: 数据接入服务实例
func NewService(log *logger.Logger, bus ports.MessageBus, cfg config.Config, shadow ports.DeviceShadowStore, rules ports.RuleEngine, ts ports.TimeSeriesSink) *Service {
	return &Service{
		log:    log,
		bus:    bus,
		cfg:    cfg,
		shadow: shadow,
		rules:  rules,
		ts:     ts,
	}
}

// AuthenticateBearer 执行Bearer Token认证
//
// 支持两种认证方式：
// 1. HTTP请求头: Authorization: Bearer {token}
// 2. URL参数: ?token={token}
//
// 认证逻辑：
// - 如果未配置认证令牌，则允许所有请求通过
// - 优先检查URL参数中的token
// - 其次检查Authorization请求头
// - 令牌匹配则认证成功
//
// 参数:
//
//	authzHeader: Authorization请求头的值
//	token: URL参数中的token值
//
// 返回:
//
//	error: 认证失败时返回错误，成功时返回nil
func (s *Service) AuthenticateBearer(authzHeader, token string) error {
	// 如果未配置认证令牌，则跳过认证
	if s.cfg.AuthToken == "" {
		return nil
	}

	// 检查是否提供了任何形式的令牌
	if authzHeader == "" && token == "" {
		return errors.New("missing token")
	}

	// 优先检查URL参数中的token
	if token != "" && token == s.cfg.AuthToken {
		return nil
	}

	// 检查Authorization请求头中的Bearer token
	if strings.HasPrefix(authzHeader, "Bearer ") {
		bearerToken := strings.TrimPrefix(authzHeader, "Bearer ")
		if bearerToken == s.cfg.AuthToken {
			return nil
		}
	}

	return errors.New("invalid token")
}

// routeTopic 根据配置和消息元数据生成目标主题
//
// 主题路由策略：
// 1. 如果消息已指定主题，直接使用
// 2. 如果配置了主题模式，根据元数据生成动态主题
// 3. 否则使用默认接入主题
//
// 支持的模式变量：
// - {tenant}: 租户标识
// - {product}: 产品标识
// - {datatype}: 数据类型
//
// 参数:
//
//	msg: 设备消息，包含元数据
//
// 返回:
//
//	string: 路由后的主题名称
//
// 示例:
//
//	模式: "iot.{tenant}.{product}.data"
//	元数据: {"tenant": "acme", "product": "sensor"}
//	结果: "iot.acme.sensor.data"
func (s *Service) routeTopic(msg Message) string {
	// 如果消息已指定主题，直接使用
	if msg.Topic != "" {
		return msg.Topic
	}

	// 如果未配置主题模式，使用默认主题
	if s.cfg.KafkaTopicPattern == "" {
		return s.cfg.IngestTopic
	}

	// 根据元数据替换模式变量
	topic := s.cfg.KafkaTopicPattern
	replacer := strings.NewReplacer(
		"{tenant}", msg.Meta["tenant"], // 租户标识
		"{product}", msg.Meta["product"], // 产品标识
		"{datatype}", msg.Meta["datatype"], // 数据类型
	)
	routedTopic := replacer.Replace(topic)

	// 如果替换后为空，回退到默认主题
	if routedTopic == "" {
		return s.cfg.IngestTopic
	}
	return routedTopic
}

// routeCmdTopic 生成下行命令的目标主题
//
// 下行命令通常需要路由到特定设备，主题格式为：
// cmd.{deviceID} 或根据配置的模式生成
//
// 参数:
//
//	deviceID: 目标设备标识
//
// 返回:
//
//	string: 命令主题名称
//
// 示例:
//
//	模式: "cmd.{device}"
//	设备ID: "sensor001"
//	结果: "cmd.sensor001"
func (s *Service) routeCmdTopic(deviceID string) string {
	topic := s.cfg.CmdTopicPattern

	// 如果未配置命令主题模式，使用默认格式
	if topic == "" {
		return "cmd." + deviceID
	}

	// 替换设备变量
	replacer := strings.NewReplacer("{device}", deviceID)
	return replacer.Replace(topic)
}

// Ingest 处理设备数据接入的完整业务流程
//
// 这是数据接入服务的核心方法，实现了完整的数据处理管道：
//
// 处理流程：
// 1. 数据验证：检查必要字段
// 2. 主题路由：确定消息目标主题
// 3. 消息发布：发布到消息总线
// 4. 影子更新：更新设备reported状态（同步）
// 5. 规则触发：异步触发规则引擎
// 6. 数据存储：异步写入时序数据库
//
// 错误处理策略：
// - 关键路径（验证、发布、影子）同步处理，出错立即返回
// - 非关键路径（规则、存储）异步处理，错误仅记录日志
//
// 参数:
//
//	ctx: 请求上下文，用于取消和超时控制
//	msg: 设备上报的消息数据
//
// 返回:
//
//	error: 处理失败时返回错误信息
func (s *Service) Ingest(ctx context.Context, msg Message) error {
	// === 1. 数据验证 ===
	if msg.DeviceID == "" {
		return errors.New("missing deviceId")
	}

	// === 2. 主题路由 ===
	// 根据配置和元数据确定目标主题
	msg.Topic = s.routeTopic(msg)

	// === 3. 消息发布（关键路径）===
	// 发布到消息总线，供下游服务消费
	if err := s.bus.Publish(ctx, msg.Topic, msg); err != nil {
		s.log.Error("message publish failed", logger.Fields{
			"deviceId": msg.DeviceID,
			"topic":    msg.Topic,
			"error":    err,
		})
		return err
	}

	s.log.Debug("message published", logger.Fields{
		"deviceId": msg.DeviceID,
		"topic":    msg.Topic,
		"size":     len(msg.Payload),
	})

	// === 4. 设备影子更新（同步处理）===
	// 解析payload为reported状态补丁
	var reported map[string]any
	if len(msg.Payload) > 0 {
		if err := json.Unmarshal(msg.Payload, &reported); err != nil {
			s.log.Warn("payload unmarshal failed", logger.Fields{
				"deviceId": msg.DeviceID,
				"error":    err,
			})
		}
	}

	// 如果启用了影子存储且有有效数据，则更新reported状态
	if s.shadow != nil && len(reported) > 0 {
		if _, err := s.shadow.UpdateReported(ctx, msg.DeviceID, reported); err != nil {
			s.log.Warn("shadow update failed", logger.Fields{
				"deviceId": msg.DeviceID,
				"error":    err,
			})
			// 影子更新失败不影响主流程，仅记录警告
		} else {
			s.log.Debug("shadow updated", logger.Fields{
				"deviceId": msg.DeviceID,
				"reported": reported,
			})
		}
	}

	// === 5. 规则引擎触发（异步处理）===
	// 异步触发规则引擎，避免阻塞主流程
	if s.rules != nil {
		go func(m Message) {
			// 使用新的上下文，避免原始请求取消影响规则处理
			ruleCtx := context.Background()

			s.log.Debug("triggering rule engine", logger.Fields{
				"deviceId": m.DeviceID,
			})

			s.rules.Process(ruleCtx, m)
		}(msg)
	}

	// === 6. 时序数据写入（异步处理）===
	// 异步写入时序数据库，避免阻塞主流程
	if s.ts != nil {
		go func(m Message) {
			// 使用新的上下文，避免原始请求取消影响数据写入
			writeCtx := context.Background()

			s.log.Debug("writing to timeseries", logger.Fields{
				"deviceId": m.DeviceID,
			})

			if err := s.ts.WriteTelemetry(writeCtx, m); err != nil {
				s.log.Warn("timeseries write failed", logger.Fields{
					"deviceId": m.DeviceID,
					"error":    err,
				})
			}
		}(msg)
	}

	return nil
}

// UpdateDesired 更新设备的期望状态并触发下行命令
//
// 此方法实现了设备影子的desired状态管理和下行命令分发：
//
// 处理流程：
// 1. 验证影子服务可用性
// 2. 更新设备的desired状态
// 3. 构造下行命令消息
// 4. 发布命令到设备专属主题
//
// 应用场景：
// - 远程控制设备状态
// - 配置参数下发
// - 固件升级指令
//
// 参数:
//
//	ctx: 请求上下文
//	deviceID: 目标设备标识
//	desired: 期望状态数据（JSON对象）
//
// 返回:
//
//	error: 操作失败时返回错误信息
func (s *Service) UpdateDesired(ctx context.Context, deviceID string, desired map[string]any) error {
	// 检查影子服务是否可用
	if s.shadow == nil {
		return errors.New("shadow not configured")
	}

	// 更新设备的desired状态
	shadow, err := s.shadow.UpdateDesired(ctx, deviceID, desired)
	if err != nil {
		s.log.Error("update desired failed", logger.Fields{
			"deviceId": deviceID,
			"desired":  desired,
			"error":    err,
		})
		return err
	}

	s.log.Info("desired state updated", logger.Fields{
		"deviceId": deviceID,
		"version":  shadow.Version,
		"desired":  shadow.Desired,
	})

	// 构造下行命令消息
	// 包含最新的desired状态和版本号
	cmdTopic := s.routeCmdTopic(deviceID)
	cmdPayload, _ := json.Marshal(map[string]any{
		"desired": shadow.Desired,
		"version": shadow.Version,
	})

	// 发布命令到设备专属主题
	cmdMsg := ports.Message{
		DeviceID: deviceID,
		Topic:    cmdTopic,
		Payload:  cmdPayload,
		QoS:      1, // 命令消息使用QoS 1确保送达
	}

	if err := s.bus.Publish(ctx, cmdTopic, cmdMsg); err != nil {
		s.log.Error("command publish failed", logger.Fields{
			"deviceId": deviceID,
			"topic":    cmdTopic,
			"error":    err,
		})
		return err
	}

	s.log.Info("command published", logger.Fields{
		"deviceId": deviceID,
		"topic":    cmdTopic,
		"version":  shadow.Version,
	})

	return nil
}

// GetShadow 获取设备的完整影子信息
//
// 此方法用于管理后台查询设备当前状态，包括：
// - reported状态（设备上报的实际状态）
// - desired状态（期望的目标状态）
// - 版本号和时间戳信息
//
// 参数:
//
//	ctx: 请求上下文
//	deviceID: 设备标识
//
// 返回:
//
//	ports.DeviceShadow: 设备影子完整信息
//	error: 查询失败时返回错误信息
func (s *Service) GetShadow(ctx context.Context, deviceID string) (ports.DeviceShadow, error) {
	// 检查影子服务是否可用
	if s.shadow == nil {
		return ports.DeviceShadow{}, errors.New("shadow not configured")
	}

	// 从存储中获取设备影子
	shadow, err := s.shadow.Get(ctx, deviceID)
	if err != nil {
		s.log.Warn("get shadow failed", logger.Fields{
			"deviceId": deviceID,
			"error":    err,
		})
		return ports.DeviceShadow{}, err
	}

	s.log.Debug("shadow retrieved", logger.Fields{
		"deviceId": deviceID,
		"version":  shadow.Version,
	})

	return shadow, nil
}

// SendCommand 直接向设备发送命令消息
//
// 此方法提供了直接的命令下发能力，绕过影子系统。
// 适用于实时命令、紧急指令等场景。
//
// 与UpdateDesired的区别：
// - SendCommand: 直接发送任意命令，不更新影子
// - UpdateDesired: 更新影子状态并生成标准命令
//
// 参数:
//
//	ctx: 请求上下文
//	deviceID: 目标设备标识
//	payload: 命令载荷数据（原始字节）
//
// 返回:
//
//	error: 发送失败时返回错误信息
func (s *Service) SendCommand(ctx context.Context, deviceID string, payload []byte) error {
	// 生成命令主题
	cmdTopic := s.routeCmdTopic(deviceID)

	// 构造命令消息
	cmdMsg := ports.Message{
		DeviceID: deviceID,
		Topic:    cmdTopic,
		Payload:  payload,
		QoS:      1, // 使用QoS 1确保命令送达
	}

	// 发布命令到消息总线
	if err := s.bus.Publish(ctx, cmdTopic, cmdMsg); err != nil {
		s.log.Error("direct command publish failed", logger.Fields{
			"deviceId": deviceID,
			"topic":    cmdTopic,
			"size":     len(payload),
			"error":    err,
		})
		return err
	}

	s.log.Info("direct command published", logger.Fields{
		"deviceId": deviceID,
		"topic":    cmdTopic,
		"size":     len(payload),
	})

	return nil
}
