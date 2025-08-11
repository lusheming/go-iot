package logger

import (
	"go.uber.org/zap"
)

type Logger struct {
	z *zap.SugaredLogger
}

type Fields map[string]any

func New(env string) *Logger {
	var l *zap.Logger
	var err error
	if env == "prod" {
		l, err = zap.NewProduction()
	} else {
		cfg := zap.NewDevelopmentConfig()
		cfg.EncoderConfig.TimeKey = "time"
		l, err = cfg.Build()
	}
	if err != nil {
		panic(err)
	}
	return &Logger{z: l.Sugar()}
}

func (l *Logger) Debug(msg string, fields Fields) {
	if fields == nil {
		l.z.Debug(msg)
		return
	}
	l.z.Debugw(msg, toKVs(fields)...)
}

func (l *Logger) Info(msg string, fields Fields) {
	if fields == nil {
		l.z.Info(msg)
		return
	}
	l.z.Infow(msg, toKVs(fields)...)
}

func (l *Logger) Warn(msg string, fields Fields) {
	if fields == nil {
		l.z.Warn(msg)
		return
	}
	l.z.Warnw(msg, toKVs(fields)...)
}

func (l *Logger) Error(msg string, fields Fields) {
	if fields == nil {
		l.z.Error(msg)
		return
	}
	l.z.Errorw(msg, toKVs(fields)...)
}

func (l *Logger) Fatal(msg string, fields Fields) {
	if fields == nil {
		l.z.Fatal(msg)
		return
	}
	l.z.Fatalw(msg, toKVs(fields)...)
}

func toKVs(f Fields) []any {
	kvs := make([]any, 0, len(f)*2)
	for k, v := range f {
		kvs = append(kvs, k, v)
	}
	return kvs
}
