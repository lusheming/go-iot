//go:build pulsar
// +build pulsar

package main

import (
	"go-iot/internal/adapters/messaging/pulsar"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

// buildPulsarBus 创建Pulsar消息总线（仅在启用pulsar构建标签时可用）
//
// 此函数只有在编译时指定了 pulsar 构建标签才会被包含。
// 使用方法: go build -tags pulsar
//
// 参数:
//
//	cfg: 应用配置，包含Pulsar连接信息
//	log: 日志记录器
//
// 返回:
//
//	ports.MessageBus: Pulsar消息总线实现
func buildPulsarBus(cfg config.Config, log *logger.Logger) ports.MessageBus {
	// 创建Pulsar总线
	bus := pulsar.New(cfg.PulsarURL, cfg.PulsarSubName)

	// 编译时检查接口实现
	var _ ports.MessageBus = bus
	return bus
}
