package main

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// byteBudget caps how many bytes speed-test traffic may move in a time window,
// per client IP and for the whole server. Concurrency limits (limits.go) bound
// how much runs at once; this bounds the total over time, so repeated use of
// the public test endpoints cannot run up unlimited bandwidth.
//
// Bytes are counted as they are sent (downloads) or received (uploads). The
// limits are checked when a transfer starts, so a transfer that is already
// running is never cut off: a test can finish even if it crosses the limit, and
// the next one is refused until the window ends. A limit of 0 disables that
// budget.
type byteBudget struct {
	perIP  int64
	global int64
	window time.Duration
	now    func() time.Time

	mu    sync.Mutex
	ips   map[string]*usage
	total usage
}

// usage is the bytes moved in the current window, which ends at resetAt.
type usage struct {
	used    int64
	resetAt time.Time
}

// roll starts a new window once the current one has ended.
func (u *usage) roll(now time.Time, window time.Duration) {
	if !now.Before(u.resetAt) {
		u.used = 0
		u.resetAt = now.Add(window)
	}
}

func newByteBudget(perIP, global int64, window time.Duration) *byteBudget {
	return &byteBudget{
		perIP:  perIP,
		global: global,
		window: window,
		now:    time.Now,
		ips:    make(map[string]*usage),
	}
}

func (b *byteBudget) enabled() bool { return b.perIP > 0 || b.global > 0 }

// allow reports whether ip may start another transfer. When it may not,
// retryAfter is how long until the budget that blocked it resets.
func (b *byteBudget) allow(ip string) (ok bool, retryAfter time.Duration) {
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.global > 0 {
		b.total.roll(now, b.window)
		if b.total.used >= b.global {
			return false, b.total.resetAt.Sub(now)
		}
	}
	if b.perIP > 0 {
		if u, found := b.ips[ip]; found {
			u.roll(now, b.window)
			if u.used >= b.perIP {
				return false, u.resetAt.Sub(now)
			}
		}
	}
	return true, 0
}

// add records n bytes moved for ip.
func (b *byteBudget) add(ip string, n int64) {
	if n <= 0 {
		return
	}
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.global > 0 {
		b.total.roll(now, b.window)
		b.total.used += n
	}
	if b.perIP > 0 {
		u, found := b.ips[ip]
		if !found {
			u = &usage{}
			b.ips[ip] = u
		}
		u.roll(now, b.window)
		u.used += n
	}
}

// sweep forgets IPs whose window has ended, so the map cannot grow forever.
func (b *byteBudget) sweep() {
	now := b.now()
	b.mu.Lock()
	defer b.mu.Unlock()
	for ip, u := range b.ips {
		if !now.Before(u.resetAt) {
			delete(b.ips, ip)
		}
	}
}

// run sweeps expired entries until ctx ends.
func (b *byteBudget) run(ctx context.Context) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.sweep()
		}
	}
}

// meter batches a request's byte counts so the shared budget lock is taken
// once per flushEvery bytes instead of on every 32 KiB write.
type meter struct {
	b       *byteBudget
	ip      string
	pending int64
}

const flushEvery = 256 * 1024

func (m *meter) add(n int) {
	m.pending += int64(n)
	if m.pending >= flushEvery {
		m.flush()
	}
}

func (m *meter) flush() {
	m.b.add(m.ip, m.pending)
	m.pending = 0
}

// middleware refuses a transfer once the IP or the server is over budget, and
// otherwise counts the bytes it sends and receives.
func (b *byteBudget) middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		if !b.enabled() {
			return next
		}
		return func(c echo.Context) error {
			ip := clientKey(c.RealIP())
			if ok, retry := b.allow(ip); !ok {
				c.Response().Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "data limit reached, try again later",
				})
			}

			m := &meter{b: b, ip: ip}
			defer m.flush()

			res := c.Response()
			res.Writer = &countingWriter{ResponseWriter: res.Writer, m: m}
			c.Request().Body = &countingBody{ReadCloser: c.Request().Body, m: m}
			return next(c)
		}
	}
}

// countingWriter counts the bytes written to the response.
type countingWriter struct {
	http.ResponseWriter
	m *meter
}

func (w *countingWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	w.m.add(n)
	return n, err
}

func (w *countingWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *countingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// countingBody counts the bytes read from the request body.
type countingBody struct {
	io.ReadCloser
	m *meter
}

func (r *countingBody) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	r.m.add(n)
	return n, err
}

// gbToBytes converts decimal gigabytes (the unit hosting providers bill in).
func gbToBytes(gb float64) int64 {
	if gb <= 0 {
		return 0
	}
	return int64(gb * 1e9)
}
