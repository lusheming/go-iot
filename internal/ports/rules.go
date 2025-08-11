package ports

import "context"

type RuleEngine interface {
	Process(ctx context.Context, msg Message) error
}
