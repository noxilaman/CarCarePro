package apiresponse

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/apperror"
	"carcarepro/apps/api/internal/pagination"
)

func Data(c *gin.Context, status int, payload any) {
	c.JSON(status, gin.H{"data": payload})
}

func List(c *gin.Context, status int, items any, page pagination.Page) {
	c.JSON(status, gin.H{
		"data":       items,
		"pagination": page,
	})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Error(c *gin.Context, err error) {
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		appErr = apperror.Internal("Internal server error")
	}

	body := gin.H{
		"error": gin.H{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	}

	if appErr.Details != nil {
		body["error"].(gin.H)["details"] = appErr.Details
	}

	c.JSON(appErr.HTTPStatus, body)
}
