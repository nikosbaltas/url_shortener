package aggregator

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type clickAggregator struct {
	counts        map[string]int64
	mu            sync.RWMutex
	persister     BatchPersister
	flushInterval time.Duration
	logger        *slog.Logger
	done          chan struct{}
	wg            sync.WaitGroup
}

func NewClickAggregator(persister BatchPersister, flushInterval time.Duration, logger *slog.Logger) ClickAggregator {
	return &clickAggregator{
		counts:        make(map[string]int64),
		persister:     persister,
		flushInterval: flushInterval,
		logger:        logger,
		done:          make(chan struct{}),
	}
}

func (c *clickAggregator) Start(ctx context.Context) {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		ticker := time.NewTicker(c.flushInterval)
		defer ticker.Stop()

		c.logger.Info("Click aggregator started", "flush_interval", c.flushInterval)

		for {
			select {
			case <-ticker.C:
				// Periodic flush
				flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := c.Flush(flushCtx); err != nil {
					c.logger.Error("Failed to flush click counts", "error", err)
				}
				cancel()

			case <-c.done:
				// Shutdown signal received - do final flush
				c.logger.Info("Click aggregator shutting down, performing final flush")
				flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				if err := c.Flush(flushCtx); err != nil {
					c.logger.Error("Failed final flush on shutdown", "error", err)
				}
				cancel()
				return // Exit the goroutine

			case <-ctx.Done():
				// Context cancelled - exit without flush (Stop() will handle graceful shutdown)
				c.logger.Info("Click aggregator context cancelled")
				return
			}
		}
	}()
}

func (c *clickAggregator) Increment(code string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[code]++
}

func (c *clickAggregator) Flush(ctx context.Context) error {
	c.mu.Lock()

	// Nothing to flush
	if len(c.counts) == 0 {
		c.mu.Unlock()
		return nil
	}

	// Copy current counts and clear the map
	copyMap := make(map[string]int64, len(c.counts))
	for code, count := range c.counts {
		copyMap[code] = count
	}
	c.counts = make(map[string]int64)

	// Unlock before expensive DB operation
	c.mu.Unlock()

	// Persist the snapshot
	if err := c.persister.BatchIncrementClicks(ctx, copyMap); err != nil {
		c.logger.Error("Failed to flush click counts", "count", len(copyMap), "error", err)
		return err
	}

	c.logger.Debug("Flushed click counts", "count", len(copyMap))
	return nil
}

func (c *clickAggregator) Stop(ctx context.Context) error {
	c.logger.Info("Stopping click aggregator")

	// Signal the goroutine to stop
	close(c.done)

	// Wait for the goroutine to finish, with context timeout support
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		c.logger.Info("Click aggregator stopped successfully")
		return nil
	case <-ctx.Done():
		c.logger.Warn("Click aggregator stop timed out", "error", ctx.Err())
		return ctx.Err()
	}
}
