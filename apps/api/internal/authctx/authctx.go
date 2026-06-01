package authctx

import (
	"strings"

	"github.com/gin-gonic/gin"

	"carcarepro/apps/api/internal/apperror"
)

const actorKey = "actor"

type Role string

const (
	RoleCompanyOwner   Role = "company_owner"
	RoleBranchManager  Role = "branch_manager"
	RoleServiceAdvisor Role = "service_advisor"
	RoleTechnician     Role = "technician"
	RoleAdmin          Role = "admin"
)

type Actor struct {
	UserID      string
	CompanyID   string
	Role        Role
	BranchIDs   []string
	AllBranches bool
}

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		actor := Actor{
			UserID:      c.GetHeader("X-User-ID"),
			CompanyID:   c.GetHeader("X-Company-ID"),
			Role:        Role(c.GetHeader("X-Role")),
			BranchIDs:   splitHeader(c.GetHeader("X-Branch-IDs")),
			AllBranches: c.GetHeader("X-All-Branches") == "true",
		}

		c.Set(actorKey, actor)
		c.Next()
	}
}

func FromGin(c *gin.Context) (Actor, error) {
	value, ok := c.Get(actorKey)
	if !ok {
		return Actor{}, apperror.Unauthorized("Authentication required")
	}

	actor, ok := value.(Actor)
	if !ok || actor.CompanyID == "" || actor.Role == "" {
		return Actor{}, apperror.Unauthorized("Authentication required")
	}

	return actor, nil
}

func (a Actor) HasRole(roles ...Role) bool {
	for _, role := range roles {
		if a.Role == role {
			return true
		}
	}
	return false
}

func (a Actor) CanAccessBranch(branchID string) bool {
	if a.AllBranches || a.Role == RoleCompanyOwner {
		return true
	}

	for _, allowed := range a.BranchIDs {
		if allowed == branchID {
			return true
		}
	}

	return false
}

func splitHeader(value string) []string {
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}

	return out
}
