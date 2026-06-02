package company

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/authctx"
)

func TestGetCurrentHandlerRequiresActor(t *testing.T) {
	router := newCompanyTestRouter(fakeCompanyRepo{
		company: Company{ID: "company-1", Name: "Car Care Pro"},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/companies/me", nil)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.Code)
	}
	assertErrorCode(t, res.Body.String(), "unauthorized")
}

func TestGetCurrentHandlerReturnsCompany(t *testing.T) {
	router := newCompanyTestRouter(fakeCompanyRepo{
		company: Company{ID: "company-1", Name: "Car Care Pro"},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/companies/me", nil)
	addActorHeaders(req, authctx.RoleCompanyOwner)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, res.Code, res.Body.String())
	}

	var body struct {
		Data Response `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body.Data.ID != "company-1" || body.Data.Name != "Car Care Pro" {
		t.Fatalf("unexpected company response: %+v", body.Data)
	}
}

func TestUpdateCurrentHandlerRequiresCompanyOwner(t *testing.T) {
	router := newCompanyTestRouter(fakeCompanyRepo{
		company: Company{ID: "company-1", Name: "Car Care Pro"},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/companies/me", strings.NewReader(`{"name":"New Name"}`))
	req.Header.Set("Content-Type", "application/json")
	addActorHeaders(req, authctx.RoleBranchManager)
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, res.Code)
	}
	assertErrorCode(t, res.Body.String(), "forbidden")
}

func newCompanyTestRouter(repo Repository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(repo))

	v1 := router.Group("/api/v1")
	v1.Use(authctx.Middleware())
	companies := v1.Group("/companies")
	companies.GET("/me", handler.GetCurrent)
	companies.PATCH("/me", handler.UpdateCurrent)

	return router
}

func addActorHeaders(req *http.Request, role authctx.Role) {
	req.Header.Set("X-Company-ID", "company-1")
	req.Header.Set("X-User-ID", "user-1")
	req.Header.Set("X-Role", string(role))
}

func assertErrorCode(t *testing.T, raw string, expected string) {
	t.Helper()

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &body); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}
	if body.Error.Code != expected {
		t.Fatalf("expected error code %q, got %q", expected, body.Error.Code)
	}
}
