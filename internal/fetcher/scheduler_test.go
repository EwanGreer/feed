package fetcher_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/stretchr/testify/assert"
)

func TestSchedulerTickTriggersFetch(t *testing.T) {
	var fetchCount atomic.Int32
	onFetch := func(feedID int64) {
		fetchCount.Add(1)
	}

	feeds := []fetcher.ScheduledFeed{
		{ID: 1, URL: "https://example.com/feed", Interval: 50 * time.Millisecond},
	}

	sched := fetcher.NewScheduler(feeds, onFetch)
	sched.Start()
	defer sched.Stop()

	time.Sleep(200 * time.Millisecond)
	assert.GreaterOrEqual(t, fetchCount.Load(), int32(2))
}

func TestSchedulerManualRefresh(t *testing.T) {
	var fetchedID atomic.Int64
	onFetch := func(feedID int64) {
		fetchedID.Store(feedID)
	}

	feeds := []fetcher.ScheduledFeed{
		{ID: 42, URL: "https://example.com/feed", Interval: time.Hour},
	}

	sched := fetcher.NewScheduler(feeds, onFetch)
	sched.Start()
	defer sched.Stop()

	sched.RefreshNow(42)
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, int64(42), fetchedID.Load())
}
