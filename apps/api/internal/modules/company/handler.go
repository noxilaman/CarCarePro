package company

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/apiresponse"
	"carcarepro/apps/api/internal/apperror"
	"carcarepro/apps/api/internal/authctx"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) GetCurrent(c *gin.Context) {
	actor, err := authctx.FromGin(c)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	response, err := h.service.GetCurrent(actor)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.Data(c, http.StatusOK, response)
}

func (h Handler) UpdateCurrent(c *gin.Context) {
	actor, err := authctx.FromGin(c)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apperror.Validation("Validation failed", err.Error()))
		return
	}

	response, err := h.service.UpdateCurrent(actor, req)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.Data(c, http.StatusOK, response)
}
