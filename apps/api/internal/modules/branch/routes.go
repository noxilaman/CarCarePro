package branch

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	group := router.Group("/branches")
	group.GET("", handler.List)
	group.POST("", handler.Create)
	group.PATCH("/:branch_id", handler.Update)
	group.DELETE("/:branch_id", handler.Delete)
}
