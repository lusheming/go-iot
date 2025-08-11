// Package config 提供应用程序配置管理功能
//
// 配置系统采用环境变量方式，支持以下功能：
// 1. 自动从环境变量加载配置
// 2. 提供合理的默认值
// 3. 支持多种协议和组件的配置
// 4. 统一的配置结构和加载方式
package config

import (
	"os"
	"strings"
)

// Config 包含应用程序的所有配置项
//
// 配置分为以下几个主要部分：
// 1. 基础配置：环境、日志、认证
// 2. 网络配置：各协议服务的监听地址
// 3. 消息总线配置：支持内存、Kafka、Pulsar
// 4. 存储配置：Redis、ClickHouse等外部存储
// 5. 业务配置：主题路由、租户管理等
type Config struct {
	// === 基础配置 ===

	// Env 运行环境标识
	// 可选值: "dev"（开发环境）, "prod"（生产环境）
	// 影响日志级别和格式
	Env string

	// AuthToken API认证令牌
	// 用于保护接入API，为空时表示不启用认证
	// 客户端需要在请求头中携带: Authorization: Bearer {token}
	AuthToken string

	// === 网络服务配置 ===

	// HTTPAddr HTTP和WebSocket服务监听地址
	// 格式: ":端口号" 或 "IP:端口号"
	// 同时提供REST API和WebSocket接入
	HTTPAddr string

	// WSPath WebSocket服务路径
	// 客户端连接地址: ws://host:port{WSPath}?deviceId=xxx&token=xxx
	WSPath string

	// MQTTAddr MQTT服务监听地址
	// 支持MQTT 3.1.1协议的设备接入
	MQTTAddr string

	// CoAPAddr CoAP服务监听地址
	// 支持CoAP协议的轻量级设备接入
	CoAPAddr string

	// LwM2MAddr LwM2M服务监听地址
	// 支持LwM2M协议的物联网设备管理
	LwM2MAddr string

	// === 消息总线配置 ===

	// BusType 消息总线类型
	// 可选值: "memory"（内存）, "kafka", "pulsar"
	// 内存适合开发和测试，Kafka/Pulsar适合生产环境
	BusType string

	// IngestTopic 默认数据接入主题
	// 设备数据将发布到此主题，下游服务可订阅处理
	IngestTopic string

	// === Kafka 配置 ===

	// KafkaBrokers Kafka代理服务器地址列表
	// 格式: "host1:port1,host2:port2" 逗号分隔
	// 支持集群模式提高可用性
	KafkaBrokers string

	// KafkaGroup Kafka消费者组ID
	// 用于负载均衡和消息去重，同一组内每条消息只被消费一次
	KafkaGroup string

	// KafkaTopics 支持订阅的Kafka主题列表
	// 格式: "topic1,topic2,topic3" 逗号分隔
	// 用于多主题订阅功能
	KafkaTopics string

	// KafkaTopicPattern 动态主题路由模式
	// 支持变量替换: {tenant}, {product}, {datatype}
	// 示例: "iot.{tenant}.{product}.data" -> "iot.tenant1.sensor.data"
	KafkaTopicPattern string

	// CmdTopicPattern 下行命令主题路由模式
	// 支持变量替换: {device}
	// 示例: "cmd.{device}" -> "cmd.device001"
	CmdTopicPattern string

	// === Pulsar 配置 ===

	// PulsarURL Pulsar服务地址
	// 格式: "pulsar://host:port" 或 "pulsar+ssl://host:port"
	PulsarURL string

	// PulsarSubName Pulsar订阅名称
	// 用于标识订阅者身份，支持共享订阅模式
	PulsarSubName string

	// === 存储服务配置 ===

	// RedisAddr Redis服务地址
	// 格式: "host:port"，用于设备影子存储
	// 为空时禁用设备影子功能
	RedisAddr string

	// === ClickHouse 时序数据库配置 ===

	// CHAddr ClickHouse服务地址
	// 格式: "host:port"，用于存储设备历史数据
	CHAddr string

	// CHDB ClickHouse数据库名
	// 时序数据将存储在此数据库中
	CHDB string

	// CHUser ClickHouse用户名
	// 用于数据库连接认证
	CHUser string

	// CHPass ClickHouse密码
	// 用于数据库连接认证
	CHPass string
}

// Load 从环境变量加载配置并返回Config实例
//
// 加载顺序：
// 1. 设置默认值
// 2. 从环境变量覆盖配置
// 3. 处理特殊格式（如CSV分割）
//
// 环境变量命名规则：
// - 统一使用 IOT_ 前缀
// - 使用大写字母和下划线
// - 与结构体字段名对应
func Load() Config {
	// 设置默认配置值
	// 这些默认值适合开发环境和快速启动
	cfg := Config{
		Env:         getEnv("IOT_ENV", "dev"),                 // 默认开发环境
		HTTPAddr:    getEnv("IOT_HTTP_ADDR", ":8080"),         // 默认8080端口
		WSPath:      getEnv("IOT_WS_PATH", "/ws"),             // 默认WebSocket路径
		MQTTAddr:    getEnv("IOT_MQTT_ADDR", ":1883"),         // MQTT标准端口
		CoAPAddr:    getEnv("IOT_COAP_ADDR", ":5683"),         // CoAP标准端口
		LwM2MAddr:   getEnv("IOT_LWM2M_ADDR", ":5684"),        // LwM2M标准端口
		AuthToken:   getEnv("IOT_AUTH_TOKEN", ""),             // 默认无认证
		BusType:     getEnv("IOT_BUS_TYPE", "memory"),         // 默认内存总线
		IngestTopic: getEnv("IOT_INGEST_TOPIC", "iot-ingest"), // 默认接入主题

		// Kafka配置
		KafkaBrokers:      getEnv("IOT_KAFKA_BROKERS", "localhost:9092"),
		KafkaGroup:        getEnv("IOT_KAFKA_GROUP", "iot-group"),
		KafkaTopics:       getEnv("IOT_KAFKA_TOPICS", ""),
		KafkaTopicPattern: getEnv("IOT_KAFKA_TOPIC_PATTERN", ""),
		CmdTopicPattern:   getEnv("IOT_CMD_TOPIC_PATTERN", "cmd.{device}"),

		// Pulsar配置
		PulsarURL:     getEnv("IOT_PULSAR_URL", "pulsar://localhost:6650"),
		PulsarSubName: getEnv("IOT_PULSAR_SUB", "iot-sub"),

		// 存储配置
		RedisAddr: getEnv("IOT_REDIS_ADDR", ""),     // 默认禁用Redis
		CHAddr:    getEnv("IOT_CH_ADDR", ""),        // 默认禁用ClickHouse
		CHDB:      getEnv("IOT_CH_DB", "iot"),       // 默认数据库名
		CHUser:    getEnv("IOT_CH_USER", "default"), // 默认用户名
		CHPass:    getEnv("IOT_CH_PASS", ""),        // 默认无密码
	}

	return cfg
}

// getEnv 获取环境变量值，如果不存在则返回默认值
//
// 这是一个通用的环境变量读取函数，简化配置加载逻辑
//
// 参数:
//
//	key: 环境变量名
//	defaultValue: 默认值，当环境变量不存在时使用
//
// 返回:
//
//	环境变量值或默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// splitCSV 将逗号分隔的字符串分割为字符串切片
//
// 功能特性：
// 1. 按逗号分割字符串
// 2. 自动去除空白字符
// 3. 过滤空字符串
// 4. 返回清理后的字符串切片
//
// 参数:
//
//	s: 要分割的CSV格式字符串，如 "a,b,c" 或 "a, b , c"
//
// 返回:
//
//	清理后的字符串切片，如 ["a", "b", "c"]
//
// 示例:
//
//	splitCSV("kafka1:9092,kafka2:9092") -> ["kafka1:9092", "kafka2:9092"]
//	splitCSV("topic1, topic2 , topic3") -> ["topic1", "topic2", "topic3"]
//	splitCSV("") -> []
func splitCSV(s string) []string {
	// 如果输入为空，返回空切片
	if s == "" {
		return []string{}
	}

	// 按逗号分割
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))

	// 遍历每个部分，去除空白并过滤空字符串
	for _, part := range parts {
		// 去除前后空白字符
		trimmed := strings.TrimSpace(part)
		// 只保留非空字符串
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
