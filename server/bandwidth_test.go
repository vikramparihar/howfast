package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
)

// fakeClock lets tests move time without sleeping.
type fakeClock struct{ t time.Time }

func (f *fakeClock) now() time.Time          { return f.t }
func (f *fakeClock) advance(d time.Duration) { f.t = f.t.Add(d) }

func newTestBudget(perIP, global int64, window time.Duration) (*byteBudget, *fakeClock) {
	clk := &fakeClock{t: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}
	b := newByteBudget(perIP, global, window)
	b.now = clk.now
	return b, clk
}

func TestPerIPBudget(t *testing.T) {
	b, clk := newTestBudget(100, 0, time.Hour)

	if ok, _ := b.allow("1.1.1.1"); !ok {
		t.Fatal("a fresh IP must be allowed")
	}
	b.add("1.1.1.1", 100)

	ok, retry := b.allow("1.1.1.1")
	if ok {
		t.Fatal("an IP at its budget must be refused")
	}
	if retry <= 0 || retry > time.Hour {
		t.Fatalf("retryAfter = %v, want within the window", retry)
	}
	if ok, _ := b.allow("2.2.2.2"); !ok {
		t.Fatal("another IP must not be affected")
	}

	clk.advance(time.Hour)
	if ok, _ := b.allow("1.1.1.1"); !ok {
		t.Fatal("the IP must be allowed again once the window ends")
	}
}

func TestGlobalBudget(t *testing.T) {
	b, clk := newTestBudget(0, 100, time.Hour)

	b.add("1.1.1.1", 60)
	b.add("2.2.2.2", 40)

	for _, ip := range []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"} {
		if ok, _ := b.allow(ip); ok {
			t.Fatalf("%s must be refused once the global budget is used up", ip)
		}
	}

	clk.advance(time.Hour)
	if ok, _ := b.allow("3.3.3.3"); !ok {
		t.Fatal("traffic must be allowed again once the window ends")
	}
}

func TestDisabledBudgetAllowsEverything(t *testing.T) {
	b, _ := newTestBudget(0, 0, time.Hour)
	if b.enabled() {
		t.Fatal("a budget with both limits at 0 must be disabled")
	}
	b.add("1.1.1.1", 1<<40)
	if ok, _ := b.allow("1.1.1.1"); !ok {
		t.Fatal("a disabled budget must never refuse")
	}
}

func TestSweepForgetsExpiredIPs(t *testing.T) {
	b, clk := newTestBudget(100, 0, time.Hour)
	b.add("1.1.1.1", 10)
	clk.advance(30 * time.Minute)
	b.add("2.2.2.2", 10)

	clk.advance(31 * time.Minute) // 1.1.1.1 expired, 2.2.2.2 has not
	b.sweep()

	if _, found := b.ips["1.1.1.1"]; found {
		t.Error("expired IP should have been removed")
	}
	if _, found := b.ips["2.2.2.2"]; !found {
		t.Error("active IP should have been kept")
	}
}

// serve sends one request through the budget middleware from the given IP.
func serve(e *echo.Echo, method, path, ip string, body io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req.RemoteAddr = ip + ":4000"
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestMiddlewareCountsDownloadedBytes(t *testing.T) {
	b, _ := newTestBudget(1000, 0, time.Hour)
	e := echo.New()
	e.GET("/download", func(c echo.Context) error {
		return c.String(http.StatusOK, strings.Repeat("x", 1000))
	}, b.middleware())

	if rec := serve(e, http.MethodGet, "/download", "9.9.9.9", nil); rec.Code != http.StatusOK {
		t.Fatalf("first download: status %d, want 200", rec.Code)
	}
	rec := serve(e, http.MethodGet, "/download", "9.9.9.9", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second download: status %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("a refused request must carry Retry-After")
	}
	if rec := serve(e, http.MethodGet, "/download", "8.8.8.8", nil); rec.Code != http.StatusOK {
		t.Fatalf("other IP: status %d, want 200", rec.Code)
	}
}

func TestMiddlewareCountsUploadedBytes(t *testing.T) {
	b, _ := newTestBudget(1000, 0, time.Hour)
	e := echo.New()
	e.POST("/upload", func(c echo.Context) error {
		_, err := io.Copy(io.Discard, c.Request().Body)
		if err != nil {
			return err
		}
		return c.NoContent(http.StatusNoContent)
	}, b.middleware())

	payload := strings.Repeat("u", 1000)
	if rec := serve(e, http.MethodPost, "/upload", "9.9.9.9", strings.NewReader(payload)); rec.Code != http.StatusNoContent {
		t.Fatalf("first upload: status %d, want 204", rec.Code)
	}
	if rec := serve(e, http.MethodPost, "/upload", "9.9.9.9", strings.NewReader(payload)); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second upload: status %d, want 429", rec.Code)
	}
}

func TestGBToBytes(t *testing.T) {
	cases := map[float64]int64{0: 0, -5: 0, 1: 1_000_000_000, 0.5: 500_000_000, 100: 100_000_000_000}
	for in, want := range cases {
		if got := gbToBytes(in); got != want {
			t.Errorf("gbToBytes(%v) = %d, want %d", in, got, want)
		}
	}
}
