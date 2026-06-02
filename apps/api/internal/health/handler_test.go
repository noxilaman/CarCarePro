package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHandleReturnsOKWhenDependenciesAreHealthy(t *testing.T) {
	router := newHealthTestRouter(
		fakeChecker{},
		fakeChecker{},
	)

	res := requestHealth(router)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	body := decodeHealthResponse(t, res)
	if body.Status != "ok" || body.MySQL != "ok" || body.Redis != "ok" {
		t.Fatalf("unexpected health response: %+v", body)
	}
}

func TestHandleReturnsDegradedWhenMySQLFails(t *testing.T) {
	router := newHealthTestRouter(
		fakeChecker{err: errors.New("mysql failed")},
		fakeChecker{},
	)

	res := requestHealth(router)

	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, res.Code)
	}

	body := decodeHealthResponse(t, res)
	if body.Status != "degraded" || body.MySQL != "error" || body.Redis != "ok" {
		t.Fatalf("unexpected health response: %+v", body)
	}
}

func TestHandleReturnsDegradedWhenRedisFails(t *testing.T) {
	router := newHealthTestRouter(
		fakeChecker{},
		fakeChecker{err: errors.New("redis failed")},
	)

	res := requestHealth(router)

	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, res.Code)
	}

	body := decodeHealthResponse(t, res)
	if body.Status != "degraded" || body.MySQL != "ok" || body.Redis != "error" {
		t.Fatalf("unexpected health response: %+v", body)
	}
}

type fakeChecker struct {
	err error
}

func (c fakeChecker) Ping(context.Context) error {
	return c.err
}

type healthResponse struct {
	Status string `json:"status"`
	MySQL  string `json:"mysql"`
	Redis  string `json:"redis"`
}

func newHealthTestRouter(mysql statusChecker, redis statusChecker) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := newWithCheckers(mysql, redis)
	router.GET("/health", handler.Handle)
	return router
}

func requestHealth(router *gin.Engine) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func decodeHealthResponse(t *testing.T, res *httptest.ResponseRecorder) healthResponse {
	t.Helper()

	var body healthResponse
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode health response: %v", err)
	}
	return body
}
