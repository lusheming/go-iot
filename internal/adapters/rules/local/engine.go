package local

import (
	"context"
	"go-iot/internal/platform/logger"
	"go-iot/internal/ports"
)

type Engine struct{ log *logger.Logger }

func New(log *logger.Logger) *Engine { return &Engine{log: log} }

func (e *Engine) Process(ctx context.Context, msg ports.Message) error {
	e.log.Debug("rule processed", logger.Fields{"deviceId": msg.DeviceID, "topic": msg.Topic})
	return nil
}

var _ ports.RuleEngine = (*Engine)(nil)
