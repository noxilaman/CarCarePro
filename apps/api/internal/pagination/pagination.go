package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Page struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type Query struct {
	Page     int
	PageSize int
}

func FromContext(c *gin.Context) Query {
	page := parsePositiveInt(c.Query("page"), DefaultPage)
	pageSize := parsePositiveInt(c.Query("page_size"), DefaultPageSize)

	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}

	return Query{Page: page, PageSize: pageSize}
}

func (q Query) Offset() int {
	return (q.Page - 1) * q.PageSize
}

func (q Query) Limit() int {
	return q.PageSize
}

func (q Query) ToPage(total int64) Page {
	return Page{Page: q.Page, PageSize: q.PageSize, Total: total}
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}

	return parsed
}
