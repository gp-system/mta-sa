package engine

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// StreamConfig limits sync processing and stream planning. Each pool applies
// backpressure independently when its queue fills.
type StreamConfig struct {
	Workers       int
	QueueCapacity int
}
type StreamStats struct {
	Groups                   uint64
	Jobs                     uint64
	QueueHighWater           int
	Processing               time.Duration
	Packets, Bytes, Failures uint64
}

func WithStreaming(config StreamConfig) Option {
	return func(c *construction) error {
		if config.Workers < 1 || config.Workers > 256 || config.QueueCapacity < 1 || config.QueueCapacity > 4096 {
			return fmt.Errorf("server: invalid stream worker or queue limit")
		}
		c.config.Streaming = config
		return nil
	}
}
func (s *Engine) StreamingStats() StreamStats {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	return s.streamStats
}

// Encoder workers live only during Run. Facade calls outside Run work inline.
func (s *Engine) startEncoders() func() {
	c := s.config.Streaming
	if c.Workers == 0 {
		c.Workers = min(4, runtime.GOMAXPROCS(0))
	}
	if c.QueueCapacity == 0 {
		c.QueueCapacity = 256
	}
	q := make(chan func(), c.QueueCapacity)
	var wg sync.WaitGroup
	for range c.Workers {
		wg.Go(func() {
			for f := range q {
				f()
			}
		})
	}
	s.streamMu.Lock()
	s.encoders = q
	s.streamMu.Unlock()
	return func() { s.streamMu.Lock(); s.encoders = nil; close(q); s.streamMu.Unlock(); wg.Wait() }
}
func streamBatch[T any, R any](queue chan func(), groups map[GroupID][]T, run func(T) R) (map[GroupID][]R, StreamStats) {
	start := time.Now()
	stats := StreamStats{Groups: uint64(len(groups))}
	result := make(map[GroupID][]R, len(groups))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for group, jobs := range groups {
		stats.Jobs += uint64(len(jobs))
		wg.Add(1)
		work := func() {
			defer wg.Done()
			out := make([]R, len(jobs))
			for i, job := range jobs {
				out[i] = run(job)
			}
			mu.Lock()
			result[group] = out
			mu.Unlock()
		}
		if queue == nil || len(groups) == 1 {
			work()
		} else {
			queue <- work
			stats.QueueHighWater = max(stats.QueueHighWater, len(queue))
		}
	}
	wg.Wait()
	stats.Processing = time.Since(start)
	return result, stats
}
func (s *Engine) recordStreamBatch(stats StreamStats) {
	s.streamStats.Groups = stats.Groups
	s.streamStats.Jobs += stats.Jobs
	s.streamStats.QueueHighWater = max(s.streamStats.QueueHighWater, stats.QueueHighWater)
	s.streamStats.Processing += stats.Processing
}
