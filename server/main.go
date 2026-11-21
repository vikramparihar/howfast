package main

import (
	"net/http"
	"os"
	"strings"

	"github.com/howfast/server/handlers"
	"github.com/howfast/server/store"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	_ = godotenv.Load(".env")

	db, err := store.Open()
	if err != nil {
		panic(err)
	}
	defer db.Close()
	handlers.SetHistoryDB(db)

	e := echo.New()
	e.HideBanner = true

	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(middleware.BodyLimit("128M"))
	e.Use(middleware.CORSWithConfig(corsConfig()))

	api := e.Group("/api")
	api.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	api.HEAD("/ping", handlers.Ping)
	api.GET("/ping", handlers.Ping)
	api.GET("/download", handlers.Download)
	api.POST("/upload", handlers.Upload)
	api.GET("/server", handlers.ServerInfo)
	api.GET("/client", handlers.EnsureClient)
	api.POST("/history", handlers.PostHistory)
	api.GET("/history", handlers.GetHistory)
	api.GET("/history/summary", handlers.GetHistorySummary)

	addr := env("ADDR", ":8080")
	e.Logger.Fatal(e.Start(addr))
}

func corsConfig() middleware.CORSConfig {
	origins := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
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
			"Range",
		},
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}