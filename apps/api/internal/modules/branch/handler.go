package branch

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/apiresponse"
	"carcarepro/apps/api/internal/apperror"
	"carcarepro/apps/api/internal/authctx"
	"carcarepro/apps/api/internal/pagination"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) List(c *gin.Context) {
	actor, err := authctx.FromGin(c)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	items, page, err := h.service.List(actor, pagination.FromContext(c), c.Query("q"))
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.List(c, http.StatusOK, items, page)
}

func (h Handler) Create(c *gin.Context) {
	actor, err := authctx.FromGin(c)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apiresponse.Error(c, apperror.Validation("Validation failed", err.Error()))
		return
	}

	response, err := h.service.Create(actor, req)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.Data(c, http.StatusCreated, response)
}

func (h Handler) Update(c *gin.Context) {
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

	response, err := h.service.Update(actor, c.Param("branch_id"), req)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.Data(c, http.StatusOK, response)
}

func (h Handler) Delete(c *gin.Context) {
	actor, err := authctx.FromGin(c)
	if err != nil {
		apiresponse.Error(c, err)
		return
	}

	if err := h.service.Delete(actor, c.Param("branch_id")); err != nil {
		apiresponse.Error(c, err)
		return
	}

	apiresponse.NoContent(c)
}
