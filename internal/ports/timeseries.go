package ports

import "context"

type TimeSeriesSink interface {
	WriteTelemetry(ctx context.Context, msg Message) error
}
