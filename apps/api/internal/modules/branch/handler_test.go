package branch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/authctx"
	"carcarepro/apps/api/internal/pagination"
)

func TestListHandlerReturnsBranchesWithPagination(t *testing.T) {
	router := newBranchTestRouter(fakeBranchRepo{
		branches: []Branch{{ID: "branch-1", CompanyID: "company-1", Name: "Rama 9"}},
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/branches?page=1&page_size=10", nil)
	addBranchActorHeaders(req, authctx.RoleCompanyOwner, "")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, res.Code, res.Body.String())
	}

	var body struct {
		Data       []Response      `json:"data"`
		Pagination pagination.Page `json:"pagination"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].ID != "branch-1" {
		t.Fatalf("unexpected branch list response: %+v", body.Data)
	}
	if body.Pagination.Page != 1 || body.Pagination.PageSize != 10 || body.Pagination.Total != 1 {
		t.Fatalf("unexpected pagination response: %+v", body.Pagination)
	}
}

func TestCreateHandlerRequiresCompanyOwner(t *testing.T) {
	router := newBranchTestRouter(fakeBranchRepo{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/branches", strings.NewReader(`{"name":"Rama 9"}`))
	req.Header.Set("Content-Type", "application/json")
	addBranchActorHeaders(req, authctx.RoleBranchManager, "branch-1")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, res.Code)
	}
	assertBranchErrorCode(t, res.Body.String(), "forbidden")
}

func TestUpdateHandlerAllowsAssignedBranchManager(t *testing.T) {
	router := newBranchTestRouter(fakeBranchRepo{
		branches: []Branch{{ID: "branch-1", CompanyID: "company-1", Name: "Rama 9"}},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/branches/branch-1", strings.NewReader(`{"name":"Rama 9 Updated"}`))
	req.Header.Set("Content-Type", "application/json")
	addBranchActorHeaders(req, authctx.RoleBranchManager, "branch-1")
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
	if body.Data.Name != "Rama 9 Updated" {
		t.Fatalf("expected updated branch name, got %+v", body.Data)
	}
}

func TestUpdateHandlerRejectsUnassignedBranchManager(t *testing.T) {
	router := newBranchTestRouter(fakeBranchRepo{
		branches: []Branch{{ID: "branch-1", CompanyID: "company-1", Name: "Rama 9"}},
	})

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/branches/branch-1", strings.NewReader(`{"name":"Rama 9 Updated"}`))
	req.Header.Set("Content-Type", "application/json")
	addBranchActorHeaders(req, authctx.RoleBranchManager, "branch-2")
	res := httptest.NewRecorder()

	router.ServeHTTP(res, req)

	if res.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, res.Code)
	}
	assertBranchErrorCode(t, res.Body.String(), "forbidden")
}

func newBranchTestRouter(repo Repository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewHandler(NewService(repo))

	v1 := router.Group("/api/v1")
	v1.Use(authctx.Middleware())
	branches := v1.Group("/branches")
	branches.GET("", handler.List)
	branches.POST("", handler.Create)
	branches.PATCH("/:branch_id", handler.Update)
	branches.DELETE("/:branch_id", handler.Delete)

	return router
}

func addBranchActorHeaders(req *http.Request, role authctx.Role, branchIDs string) {
	req.Header.Set("X-Company-ID", "company-1")
	req.Header.Set("X-User-ID", "user-1")
	req.Header.Set("X-Role", string(role))
	if branchIDs != "" {
		req.Header.Set("X-Branch-IDs", branchIDs)
	}
}

func assertBranchErrorCode(t *testing.T, raw string, expected string) {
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
