package engine

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// StreamConfig limits concurrent encoding and each group's pending jobs. Full
// queues apply backpressure; lifecycle work is never dropped. Movement is also
// retained in this first implementation (no lossy coalescing).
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

// streamBatch uses one bounded queue per group and a shared worker pool. A
// group is claimed by exactly one worker per batch. Batches are serialized by
// streamMu, including output, so no obsolete batch can overtake a transition.
// Workers exist only while a batch is running; no background goroutines remain
// after a failed start, a pre-Run facade call, or shutdown.
func streamBatch[T any, R any](config StreamConfig, groups map[GroupID][]T, run func(T) R) (map[GroupID][]R, StreamStats) {
	if config.Workers == 0 {
		config.Workers = min(4, runtime.GOMAXPROCS(0))
	}
	if config.QueueCapacity == 0 {
		config.QueueCapacity = 8
	}
	start := time.Now()
	stats := StreamStats{Groups: uint64(len(groups))}
	result := make(map[GroupID][]R, len(groups))
	var mu sync.Mutex
	ready := make(chan GroupID)
	var wg sync.WaitGroup
	for n := 0; n < min(config.Workers, len(groups)); n++ {
		wg.Go(func() {
			for group := range ready {
				// This group is owned by this worker. QueueCapacity bounds admission;
				// producers fill the next chunk only after the previous one is consumed.
				jobs := groups[group]
				out := make([]R, 0, len(jobs))
				queue := make(chan T, config.QueueCapacity)
				for len(jobs) > 0 {
					n := min(len(jobs), cap(queue))
					for _, job := range jobs[:n] {
						queue <- job
					}
					jobs = jobs[n:]
					for i := 0; i < n; i++ {
						out = append(out, run(<-queue))
					}
				}
				mu.Lock()
				result[group] = out
				mu.Unlock()
			}
		})
	}
	for group, jobs := range groups {
		stats.Jobs += uint64(len(jobs))
		stats.QueueHighWater = max(stats.QueueHighWater, min(config.QueueCapacity, len(jobs)))
		ready <- group
	}
	close(ready)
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
