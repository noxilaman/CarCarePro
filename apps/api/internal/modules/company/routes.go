package company

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.RouterGroup, db *gorm.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	group := router.Group("/companies")
	group.GET("/me", handler.GetCurrent)
	group.PATCH("/me", handler.UpdateCurrent)
}
