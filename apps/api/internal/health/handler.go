package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/database"
	appredis "carcarepro/apps/api/internal/redis"
)

type Handler struct {
	db    database.DB
	redis appredis.Client
}

func New(db database.DB, redis appredis.Client) Handler {
	return Handler{db: db, redis: redis}
}

func (h Handler) Handle(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	mysqlStatus := "ok"
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		mysqlStatus = "error"
	}

	redisStatus := "ok"
	if err := h.redis.Ping(ctx).Err(); err != nil {
		redisStatus = "error"
	}

	statusCode := http.StatusOK
	status := "ok"
	if mysqlStatus != "ok" || redisStatus != "ok" {
		statusCode = http.StatusServiceUnavailable
		status = "degraded"
	}

	c.JSON(statusCode, gin.H{
		"status": status,
		"mysql":  mysqlStatus,
		"redis":  redisStatus,
	})
}
