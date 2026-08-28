package ticker

import (
	"context"
	"log"
	"time"

	tui "github.com/metaspartan/gotui/v5"

	logger "github.com/pretty-weed/poyekhali/log"
)

const (
	DefaultTick = (666 * time.Millisecond)
)

const (
	// picked a number a few higher than any of the used one
	TickEvent tui.EventType = 13
)

type Ticker struct {
	*time.Ticker
	ctx context.Context
}

func (t *Ticker) Start(ctx context.Context) {
	tick := 0
	defer t.Stop()
	for {
		select {
		case <-t.ctx.Done():
			return
		case <-t.C:
			if tick%10 == 0 {
				logger.Log("Tick %d", tick)
			}
			tick += 1
		}
	}
}

func NewTicker(interval time.Duration, ctx context.Context) Ticker {
	if interval == time.Duration(0) {
		interval = DefaultTick
	}
	t := Ticker{time.NewTicker(interval), ctx}
	done := make(chan struct{})

	time.Sleep(5 * time.Second)
	t.Stop()
	done <- struct{}{}
	log.Println("Done")
	return t
}

func StartTicker(interval time.Duration, ctx context.Context) {
	t := NewTicker(interval, ctx)
	go t.Start(ctx)
}
