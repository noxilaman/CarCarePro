package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"carcarepro/apps/api/internal/authctx"
	"carcarepro/apps/api/internal/config"
	"carcarepro/apps/api/internal/database"
	healthhandler "carcarepro/apps/api/internal/health"
	apilogger "carcarepro/apps/api/internal/logger"
	appmiddleware "carcarepro/apps/api/internal/middleware"
	"carcarepro/apps/api/internal/modules/branch"
	"carcarepro/apps/api/internal/modules/company"
	"carcarepro/apps/api/internal/modules/user"
	appqueue "carcarepro/apps/api/internal/queue"
	appredis "carcarepro/apps/api/internal/redis"
)

func main() {
	cfg := config.Load()
	log := apilogger.New(cfg.AppEnv)
	validate := validator.New()
	_ = validate

	db, err := database.Connect(cfg)
	if err != nil {
		log.Error("mysql connection failed", slog.Any("error", err))
		os.Exit(1)
	}

	redisClient := appredis.NewClient(cfg)
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Error("redis connection failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer redisClient.Close()

	asynqClient := appqueue.NewClient(cfg)
	defer asynqClient.Close()

	router := buildRouter(log, db, redisClient)
	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.AppPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("api listening", slog.String("port", cfg.AppPort))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("api server failed", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	waitForShutdown(log, server)
}

func buildRouter(log *slog.Logger, db *gorm.DB, redisClient appredis.Client) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(appmiddleware.RequestID())
	router.Use(appmiddleware.RequestLogger(log))
	router.Use(gin.Recovery())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	health := healthhandler.New(db, redisClient)
	router.GET("/health", health.Handle)

	v1 := router.Group("/api/v1")
	v1.Use(authctx.Middleware())
	company.RegisterRoutes(v1, db)
	branch.RegisterRoutes(v1, db)
	user.RegisterRoutes(v1, db)
	registerPlaceholderRoutes(v1)

	return router
}

func registerPlaceholderRoutes(v1 *gin.RouterGroup) {
	modules := map[string]string{
		"/auth":      "auth",
		"/customers": "customer",
		"/vehicles":  "vehicle",
		"/services":  "catalog",
		"/workflows": "workflow",
		"/bookings":  "booking",
		"/jobs":      "job",
		"/qc":        "qc",
		"/exports":   "export",
		"/dashboard": "dashboard",
	}

	for path, moduleName := range modules {
		name := moduleName
		v1.GET(path, func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"module": name,
				"status": "not_implemented",
			})
		})
	}
}

func waitForShutdown(log *slog.Logger, server *http.Server) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", slog.Any("error", err))
		return
	}

	log.Info("api stopped")
}
