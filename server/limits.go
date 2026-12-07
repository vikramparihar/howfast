package main

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// transferSlots limits concurrent download or upload transfers.
//
// A request first takes a slot for its client IP (perIPMax), then a slot in the
// server-wide pool shared by downloads and uploads (global). If no slot frees up
// within wait, the request gets 429. Waiting instead of rejecting straight away
// means people behind a shared IP (mobile carriers, offices, schools, households)
// are served in turn rather than seeing a failed test.
type transferSlots struct {
	perIPMax int
	global   chan struct{}
	wait     time.Duration

	mu  sync.Mutex
	ips map[string]*ipSlots
}

// ipSlots is the per-IP semaphore. refs counts requests holding or waiting for
// it, so the entry can be removed when nobody needs it.
type ipSlots struct {
	sem  chan struct{}
	refs int
}

func newTransferSlots(perIPMax int, global chan struct{}, wait time.Duration) *transferSlots {
	return &transferSlots{
		perIPMax: perIPMax,
		global:   global,
		wait:     wait,
		ips:      make(map[string]*ipSlots),
	}
}

// acquire returns a release func once both slots are held, or false if ctx ends first.
func (t *transferSlots) acquire(ctx context.Context, ip string) (func(), bool) {
	t.mu.Lock()
	s, ok := t.ips[ip]
	if !ok {
		s = &ipSlots{sem: make(chan struct{}, t.perIPMax)}
		t.ips[ip] = s
	}
	s.refs++
	t.mu.Unlock()

	unref := func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		s.refs--
		if s.refs == 0 {
			delete(t.ips, ip)
		}
	}

	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		unref()
		return nil, false
	}

	select {
	case t.global <- struct{}{}:
	case <-ctx.Done():
		<-s.sem
		unref()
		return nil, false
	}

	return func() {
		<-t.global
		<-s.sem
		unref()
	}, true
}

func (t *transferSlots) middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx, cancel := context.WithTimeout(c.Request().Context(), t.wait)
			defer cancel()

			release, ok := t.acquire(ctx, clientKey(c.RealIP()))
			if !ok {
				c.Response().Header().Set("Retry-After", "5")
				return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "server busy, try again"})
			}
			defer release()
			return next(c)
		}
	}
}
