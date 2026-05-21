package fetcher

import (
	"sync"
	"time"
)

type ScheduledFeed struct {
	ID       int64
	URL      string
	Interval time.Duration
}

type Scheduler struct {
	feeds     []ScheduledFeed
	onFetch   func(feedID int64)
	refreshCh chan int64
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

func NewScheduler(feeds []ScheduledFeed, onFetch func(feedID int64)) *Scheduler {
	return &Scheduler{
		feeds:     feeds,
		onFetch:   onFetch,
		refreshCh: make(chan int64, 16),
		stopCh:    make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.wg.Add(1)
	go s.run()
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.wg.Wait()
}

func (s *Scheduler) RefreshNow(feedID int64) {
	select {
	case s.refreshCh <- feedID:
	default:
	}
}

func (s *Scheduler) RefreshAll() {
	for _, f := range s.feeds {
		s.RefreshNow(f.ID)
	}
}

func (s *Scheduler) UpdateFeeds(feeds []ScheduledFeed) {
	s.feeds = feeds
}

func (s *Scheduler) run() {
	defer s.wg.Done()

	nextFetch := make(map[int64]time.Time)
	now := time.Now()
	for _, f := range s.feeds {
		nextFetch[f.ID] = now.Add(-f.Interval)
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case feedID := <-s.refreshCh:
			s.onFetch(feedID)
		case now := <-ticker.C:
			for _, f := range s.feeds {
				if due, ok := nextFetch[f.ID]; ok && now.After(due) {
					s.onFetch(f.ID)
					nextFetch[f.ID] = now.Add(f.Interval)
				}
			}
		}
	}
}
