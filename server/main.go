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
	e.Use(middleware.CORSWithConfig(corsConfig()))

	if problem := handlers.AdminConfigProblem(); problem != "" {
		log.Printf("admin API disabled: %s", problem)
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

	api.HEAD("/ping", handlers.Ping)
	api.GET("/ping", handlers.Ping)
	api.GET("/download", handlers.Download, downloads.middleware())
	api.POST("/upload", handlers.Upload, middleware.BodyLimit("128M"), uploads.middleware())
	api.GET("/server", handlers.ServerInfo)
	// Each new visitor creates an audit row, so cap how fast IDs can be issued.
	api.GET("/client", handlers.EnsureClient, newRateLimiter(300, 300, "too many requests, try again later"))
	api.POST("/history", handlers.PostHistory)
	api.GET("/history", handlers.GetHistory)
	api.GET("/history/summary", handlers.GetHistorySummary)

	// Admin routes — login is public; all others require a valid JWT.
	admin := api.Group("/admin")
	// 5 login attempts per client IP, refilling one every 12 seconds.
	admin.POST("/login", handlers.AdminLogin, newRateLimiter(5, 5, "too many login attempts, try again later"))
	admin.Use(handlers.AdminJWTMiddleware)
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
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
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

func corsConfig() middleware.CORSConfig {
	origins := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:5174",
		"http://127.0.0.1:5174",
	}
	allowCreds := true
	if v := os.Getenv("ALLOWED_ORIGINS"); v != "" {
		parts := strings.Split(v, ",")
		origins = make([]string, 0, len(parts))
		for _, o := range parts {
			o = strings.TrimSpace(o)
			if o != "" {
				origins = append(origins, o)
			}
		}
		if len(origins) == 1 && origins[0] == "*" {
			allowCreds = false
		}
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
	}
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

func envDuration(key string, fallback time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(key)); err == nil && d > 0 {
		return d
	}
	return fallback
}
