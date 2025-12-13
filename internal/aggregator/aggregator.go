package aggregator

import "context"

type ClickAggregator interface {
	Increment(code string)
	Flush(ctx context.Context) error
	Start(ctx context.Context)
	Stop(ctx context.Context) error
}

type BatchPersister interface {
	BatchIncrementClicks(ctx context.Context, counts map[string]int64) error
}
