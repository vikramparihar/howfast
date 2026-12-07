package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/howfast/server/handlers"
	"github.com/howfast/server/store"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"
)

const uploadPath = "/api/upload"

func main() {
	loadEnv()

	// ctx is cancelled on Ctrl+C or SIGTERM (what PM2 sends on stop/restart).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open()
	if err != nil {
		panic(err)
	}
	defer db.Close()
	handlers.SetHistoryDB(db)
	handlers.SetAuditDB(db)
	handlers.SetAdminDB(db)
	go db.RunRetention(ctx, time.Hour)

	e := echo.New()
	e.HideBanner = true
	// Trust X-Forwarded-For from reverse proxies so c.RealIP() returns the
	// actual client IP rather than the proxy's address.
	e.IPExtractor = echo.ExtractIPFromXFFHeader()

	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	// JSON endpoints only need small bodies; the upload test gets its own limit.
	e.Use(middleware.BodyLimitWithConfig(middleware.BodyLimitConfig{
		Limit:   "64K",
		Skipper: func(c echo.Context) bool { return c.Path() == uploadPath },
	}))
	if cors, ok := corsConfig(); ok {
		e.Use(middleware.CORSWithConfig(cors))
	} else {
		log.Printf("CORS disabled (same-origin only): set ALLOWED_ORIGINS, or APP_ENV=development for localhost")
	}

	if problem := handlers.AdminConfigProblem(); problem != "" {
		log.Printf("admin API disabled: %s", problem)
	}

	// A typo here must not silently fall back to trusting the Host header.
	if err := handlers.SetPublicBaseURL(os.Getenv("PUBLIC_BASE_URL")); err != nil {
		log.Fatalf("PUBLIC_BASE_URL: %v", err)
	}
	if !handlers.HasPublicBaseURL() && !isDev() {
		log.Printf("PUBLIC_BASE_URL is not set: /api/server URLs are built from the request Host header")
	}

	api := e.Group("/api")
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	// Transfer limits: each IP gets MAX_TRANSFERS_PER_IP slots, and the whole
	// server is capped at MAX_CONCURRENT_TRANSFERS. Extra requests wait up to
	// TRANSFER_QUEUE_WAIT for a slot before getting 429.
	globalSlots := make(chan struct{}, envInt("MAX_CONCURRENT_TRANSFERS", 200))
	perIP := envInt("MAX_TRANSFERS_PER_IP", 30)
	queueWait := envDuration("TRANSFER_QUEUE_WAIT", 10*time.Second)
	downloads := newTransferSlots(perIP, globalSlots, queueWait)
	uploads := newTransferSlots(perIP, globalSlots, queueWait)

	// Bandwidth budget: the slots above limit how much runs at once, this limits
	// the total bytes moved over time. Each IP may move IP_BANDWIDTH_GB per
	// BANDWIDTH_WINDOW (generous, because mobile carriers and offices put many
	// people behind one IP), and GLOBAL_BANDWIDTH_GB caps the whole server. Set
	// either to 0 to turn that budget off. Size the global one from your
	// hosting plan's bandwidth quota; it is off by default.
	budget := newByteBudget(
		gbToBytes(envFloat("IP_BANDWIDTH_GB", 100)),
		gbToBytes(envFloat("GLOBAL_BANDWIDTH_GB", 0)),
		envDuration("BANDWIDTH_WINDOW", 24*time.Hour),
	)
	go budget.run(ctx)
	log.Printf("bandwidth budget per %s: %s per IP, %s server-wide",
		budget.window, describeGB(budget.perIP), describeGB(budget.global))

	// A test sends ~5 pings, so 600/min per IP is far above normal use. HEAD and
	// GET share one limiter.
	pingLimit := newRateLimiter(600, 100, "too many requests, try again later")
	api.HEAD("/ping", handlers.Ping, pingLimit)
	api.GET("/ping", handlers.Ping, pingLimit)
	api.GET("/download", handlers.Download, budget.middleware(), downloads.middleware())
	api.POST("/upload", handlers.Upload, middleware.BodyLimit("128M"), budget.middleware(), uploads.middleware())
	api.GET("/server", handlers.ServerInfo)
	// Returns the visitor's IP (city/ISP lookup is disabled). Rate limited to
	// keep it cheap to call.
	api.GET("/client-info", handlers.ClientInfoHandler, newRateLimiter(60, 20, "too many requests, try again later"))
	// Each new visitor creates an audit row, so cap how fast IDs can be issued.
	api.GET("/client", handlers.EnsureClient, newRateLimiter(300, 300, "too many requests, try again later"))
	// Every history request writes an audit row, and saves write a test row, so
	// both a per-IP and a per-client limit apply. The per-IP bucket is the real
	// protection, because a client id costs nothing to mint. The per-client
	// bucket stops one noisy browser using up the allowance of everyone sharing
	// its IP. The per-IP numbers are generous for the same shared-IP reason.
	const historyLimitMsg = "too many requests, try again later"
	historyReadIP := newRateLimiter(300, 100, historyLimitMsg)
	historyReadClient := newClientRateLimiter(30, 15, historyLimitMsg)
	historyWriteIP := newRateLimiter(120, 30, historyLimitMsg)
	historyWriteClient := newClientRateLimiter(10, 5, historyLimitMsg)
	api.POST("/history", handlers.PostHistory, historyWriteIP, historyWriteClient)
	api.GET("/history", handlers.GetHistory, historyReadIP, historyReadClient)
	api.GET("/history/summary", handlers.GetHistorySummary, historyReadIP, historyReadClient)

	// Admin routes — login is public; all others require a valid JWT.
	admin := api.Group("/admin")
	// 5 login attempts per client IP, refilling one every 12 seconds.
	admin.POST("/login", handlers.AdminLogin, newRateLimiter(5, 5, "too many login attempts, try again later"))
	admin.Use(handlers.AdminJWTMiddleware)
	admin.POST("/logout", handlers.AdminLogout)
	admin.GET("/stats", handlers.AdminStats)
	admin.GET("/clients", handlers.AdminClients)
	admin.GET("/tests", handlers.AdminTests)
	admin.GET("/audit", handlers.AdminAudit)
	admin.GET("/trends", handlers.AdminTrends)

	// Timeouts stop slow or stalled connections from holding resources forever.
	// The read/write limits are generous because a 128 MB upload or download
	// can take minutes on a slow link.
	e.Server.ReadHeaderTimeout = 10 * time.Second
	e.Server.ReadTimeout = 15 * time.Minute
	e.Server.WriteTimeout = 15 * time.Minute
	e.Server.IdleTimeout = 2 * time.Minute

	addr := env("ADDR", ":8080")
	go func() {
		if err := e.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			e.Logger.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down, finishing in-flight requests")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

// newRateLimiter allows burst requests per client IP, refilling perMinute each minute.
func newRateLimiter(perMinute float64, burst int, message string) echo.MiddlewareFunc {
	return newKeyedRateLimiter(perMinute, burst, message, nil)
}

// newClientRateLimiter is like newRateLimiter but keyed by the client_id cookie,
// falling back to the IP for requests without a valid cookie.
func newClientRateLimiter(perMinute float64, burst int, message string) echo.MiddlewareFunc {
	return newKeyedRateLimiter(perMinute, burst, message, func(c echo.Context) (string, error) {
		if id := handlers.ClientID(c); id != "" {
			return "client:" + id, nil
		}
		return "ip:" + clientKey(c.RealIP()), nil
	})
}

// ipKey groups requests by client IP (IPv6 by /64, see clientKey).
func ipKey(c echo.Context) (string, error) {
	return clientKey(c.RealIP()), nil
}

// newKeyedRateLimiter groups requests by key (the client IP when key is nil).
func newKeyedRateLimiter(perMinute float64, burst int, message string, key middleware.Extractor) echo.MiddlewareFunc {
	if key == nil {
		key = ipKey
	}
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		IdentifierExtractor: key,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{
			Rate:      rate.Limit(perMinute / 60.0),
			Burst:     burst,
			ExpiresIn: 15 * time.Minute,
		}),
		DenyHandler: func(c echo.Context, _ string, _ error) error {
			c.Response().Header().Set("Retry-After", "60")
			return c.JSON(http.StatusTooManyRequests, map[string]string{"error": message})
		},
	})
}

// isDev reports whether APP_ENV=development, which enables the localhost
// origins for the Vite dev servers when ALLOWED_ORIGINS is not set.
func isDev() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development")
}

// corsConfig builds the CORS settings. It returns false when no origin is
// allowed, in which case CORS must stay off: an empty origin list would make
// Echo fall back to allowing every origin.
func corsConfig() (middleware.CORSConfig, bool) {
	var origins []string
	allowCreds := true
	if v := os.Getenv("ALLOWED_ORIGINS"); v != "" {
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
		if len(origins) == 1 && origins[0] == "*" {
			allowCreds = false
		}
	} else if isDev() {
		origins = []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:5174",
			"http://127.0.0.1:5174",
		}
	}
	if len(origins) == 0 {
		return middleware.CORSConfig{}, false
	}

	return middleware.CORSConfig{
		AllowOrigins:     origins,
		AllowCredentials: allowCreds,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodHead,
			http.MethodPost,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"Range",
		},
	}, true
}

func loadEnv() {
	raw, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	envMap, err := godotenv.Unmarshal(string(raw))
	if err != nil {
		return
	}
	for k, v := range envMap {
		if _, exists := os.LookupEnv(k); exists {
			continue
		}
		_ = os.Setenv(k, v)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return fallback
}

// envFloat reads a decimal setting. Unlike envInt it accepts 0, which the
// bandwidth budgets use to mean "off".
func envFloat(key string, fallback float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil && v >= 0 {
		return v
	}
	return fallback
}

// describeGB formats a byte budget for the startup log; 0 means no limit.
func describeGB(b int64) string {
	if b <= 0 {
		return "unlimited"
	}
	return strconv.FormatFloat(float64(b)/1e9, 'f', -1, 64) + " GB"
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(key)); err == nil && d > 0 {
		return d
	}
	return fallback
}
