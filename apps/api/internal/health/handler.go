package health

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/database"
	appredis "carcarepro/apps/api/internal/redis"
)

type Handler struct {
	mysql statusChecker
	redis statusChecker
}

func New(db database.DB, redis appredis.Client) Handler {
	return Handler{
		mysql: mysqlChecker{db: db},
		redis: redisChecker{client: redis},
	}
}

type statusChecker interface {
	Ping(ctx context.Context) error
}

type mysqlChecker struct {
	db database.DB
}

func (c mysqlChecker) Ping(ctx context.Context) error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

type redisChecker struct {
	client appredis.Client
}

func (c redisChecker) Ping(ctx context.Context) error {
	if c.client == nil {
		return errors.New("redis client is nil")
	}
	return c.client.Ping(ctx).Err()
}

func newWithCheckers(mysql statusChecker, redis statusChecker) Handler {
	return Handler{mysql: mysql, redis: redis}
}

func (h Handler) Handle(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	mysqlStatus := "ok"
	if err := h.mysql.Ping(ctx); err != nil {
		mysqlStatus = "error"
	}

	redisStatus := "ok"
	if err := h.redis.Ping(ctx); err != nil {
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
