//go:build !pulsar
// +build !pulsar

package main

import (
	"go-iot/internal/adapters/messaging/memorybus"
	"go-iot/internal/platform/config"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

// buildPulsarBus 当未启用pulsar构建标签时的存根实现
//
// 此函数在没有指定 pulsar 构建标签时提供默认实现，
// 避免编译错误并回退到内存总线。
//
// 参数:
//
//	cfg: 应用配置（未使用）
//	log: 日志记录器
//
// 返回:
//
//	ports.MessageBus: 内存总线实现（作为回退）
func buildPulsarBus(cfg config.Config, log *logger.Logger) ports.MessageBus {
	log.Warn("pulsar bus requested but not compiled in, falling back to memory bus", logger.Fields{
		"hint": "rebuild with: go build -tags pulsar",
	})

	// 回退到内存总线
	return memorybus.New()
}
