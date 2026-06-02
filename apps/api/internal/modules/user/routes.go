package user

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	group := router.Group("/users")
	group.GET("", handler.List)
	group.POST("", handler.Create)
	group.PATCH("/:user_id", handler.Update)
	group.DELETE("/:user_id", handler.Delete)
}
