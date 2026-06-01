package pagination

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFromContextDefaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

	query := FromContext(ctx)

	if query.Page != DefaultPage || query.PageSize != DefaultPageSize {
		t.Fatalf("expected defaults, got %+v", query)
	}
}

func TestFromContextClampsPageSize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/test?page=2&page_size=500", nil)

	query := FromContext(ctx)

	if query.Page != 2 {
		t.Fatalf("expected page 2, got %d", query.Page)
	}
	if query.PageSize != MaxPageSize {
		t.Fatalf("expected max page size %d, got %d", MaxPageSize, query.PageSize)
	}
}
