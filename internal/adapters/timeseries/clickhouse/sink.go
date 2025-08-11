package clickhouse

import (
	"context"
	"time"

	"go-iot/internal/ports"

	ch "github.com/ClickHouse/clickhouse-go/v2"
)

// Sink 以批处理方式写入 ClickHouse，并带简单重试策略。
// 为简化演示，此处仅演示单条/单批写入，生产建议使用缓冲队列聚合多条后批量写入。

type Sink struct{ conn ch.Conn }

func New(addr, user, pass, db string) (*Sink, error) {
	opt := &ch.Options{
		Addr:     []string{addr},
		Auth:     ch.Auth{Database: db, Username: user, Password: pass},
		Settings: ch.Settings{"max_execution_time": 60},
	}
	c, err := ch.Open(opt)
	if err != nil {
		return nil, err
	}
	return &Sink{conn: c}, nil
}

func (s *Sink) WriteTelemetry(ctx context.Context, msg ports.Message) error {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		batch, err := s.conn.PrepareBatch(ctx, "INSERT INTO telemetry")
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		if err := batch.Append(msg.DeviceID, time.Now(), msg.Topic, string(msg.Payload)); err != nil {
			lastErr = err
			_ = batch.Abort()
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		if err := batch.Send(); err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		return nil
	}
	return lastErr
}

var _ ports.TimeSeriesSink = (*Sink)(nil)
