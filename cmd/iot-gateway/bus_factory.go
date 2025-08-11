// Package main 提供消息总线工厂函数
//
// 此文件包含根据配置创建不同类型消息总线的工厂函数。
// 支持的总线类型：
// 1. memory - 内存总线，适合开发和测试
// 2. kafka - Kafka总线，适合生产环境
// 3. pulsar - Pulsar总线，需要构建标签启用
package main

import (
	"go-iot/internal/adapters/messaging/kafka"
	"go-iot/internal/adapters/messaging/memorybus"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
	"strings"
)

// buildBus 根据配置创建对应的消息总线实现
//
// 这是一个工厂函数，实现了策略模式，根据配置动态选择总线类型。
// 每种总线都实现了 ports.MessageBus 接口，保证了可替换性。
//
// 支持的总线类型：
// - "memory": 内存总线，消息在进程内传递，重启后数据丢失
// - "kafka": Kafka分布式消息队列，支持持久化和集群
// - "pulsar": Apache Pulsar消息系统，需要编译时启用
//
// 参数:
//
//	cfg: 应用配置，包含总线类型和连接信息
//	log: 日志记录器，用于记录总线创建过程
//
// 返回:
//
//	ports.MessageBus: 消息总线接口实现
func buildBus(cfg config.Config, log *logger.Logger) ports.MessageBus {
	switch cfg.BusType {
	case "kafka":
		// 创建Kafka总线
		// 需要解析Kafka代理地址列表（CSV格式转切片）
		brokers := splitCSV(cfg.KafkaBrokers)
		if len(brokers) == 0 {
			log.Warn("kafka brokers not configured, falling back to memory bus", nil)
			return memorybus.New()
		}

		log.Info("initializing kafka message bus", logger.Fields{
			"brokers": brokers,
			"group":   cfg.KafkaGroup,
		})

		// 创建Kafka总线，传入代理列表和消费者组
		bus := kafka.New(brokers, cfg.KafkaGroup)

		// 编译时检查接口实现
		var _ ports.MessageBus = bus
		return bus

	case "pulsar":
		// 创建Pulsar总线（需要构建标签启用）
		log.Info("initializing pulsar message bus", logger.Fields{
			"url": cfg.PulsarURL,
			"sub": cfg.PulsarSubName,
		})

		// 尝试创建Pulsar总线
		// 注意：这里需要条件编译，如果没有pulsar标签会编译失败
		return buildPulsarBus(cfg, log)

	default:
		// 默认使用内存总线
		if cfg.BusType != "memory" {
			log.Warn("unknown bus type, falling back to memory", logger.Fields{
				"requested": cfg.BusType,
				"fallback":  "memory",
			})
		}

		log.Info("initializing memory message bus", nil)

		// 创建内存总线
		bus := memorybus.New()

		// 编译时检查接口实现
		var _ ports.MessageBus = bus
		return bus
	}
}

// splitCSV 将逗号分隔的字符串转换为字符串切片
//
// 这是一个辅助函数，用于处理配置中的CSV格式字符串。
// 自动处理空白字符和空字符串。
//
// 参数:
//
//	s: 逗号分隔的字符串，如 "broker1:9092,broker2:9092"
//
// 返回:
//
//	[]string: 清理后的字符串切片
//
// 示例:
//
//	splitCSV("kafka1:9092, kafka2:9092 ") -> ["kafka1:9092", "kafka2:9092"]
//	splitCSV("") -> []
func splitCSV(s string) []string {
	if s == "" {
		return []string{}
	}

	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
