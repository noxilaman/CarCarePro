package branch

import (
	"testing"

	"carcarepro/apps/api/internal/authctx"
	"carcarepro/apps/api/internal/pagination"
)

type fakeBranchRepo struct {
	branches []Branch
}

func (r fakeBranchRepo) List(filters ListFilters, page pagination.Query) ([]Branch, int64, error) {
	return r.branches, int64(len(r.branches)), nil
}

func (r fakeBranchRepo) FindByID(companyID string, branchID string) (Branch, error) {
	for _, branch := range r.branches {
		if branch.CompanyID == companyID && branch.ID == branchID {
			return branch, nil
		}
	}
	return Branch{}, ErrNotFound
}

func (r fakeBranchRepo) Create(branch Branch) (Branch, error) {
	return branch, nil
}

func (r fakeBranchRepo) Update(branch Branch) (Branch, error) {
	return branch, nil
}

func (r fakeBranchRepo) Delete(branch Branch) error {
	return nil
}

func TestCreateRequiresCompanyOwner(t *testing.T) {
	service := NewService(fakeBranchRepo{})

	_, err := service.Create(
		authctx.Actor{CompanyID: "company-1", Role: authctx.RoleBranchManager},
		CreateRequest{Name: "Rama 9"},
	)

	if err == nil {
		t.Fatal("expected forbidden error")
	}
}

func TestBranchManagerCanUpdateAssignedBranch(t *testing.T) {
	service := NewService(fakeBranchRepo{
		branches: []Branch{{ID: "branch-1", CompanyID: "company-1", Name: "Rama 9"}},
	})
	name := "Rama 9 Updated"

	res, err := service.Update(
		authctx.Actor{
			CompanyID: "company-1",
			Role:      authctx.RoleBranchManager,
			BranchIDs: []string{"branch-1"},
		},
		"branch-1",
		UpdateRequest{Name: &name},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res.Name != name {
		t.Fatalf("expected updated name %q, got %q", name, res.Name)
	}
}

func TestBranchManagerCannotUpdateUnassignedBranch(t *testing.T) {
	service := NewService(fakeBranchRepo{
		branches: []Branch{{ID: "branch-1", CompanyID: "company-1", Name: "Rama 9"}},
	})

	_, err := service.Update(
		authctx.Actor{
			CompanyID: "company-1",
			Role:      authctx.RoleBranchManager,
			BranchIDs: []string{"branch-2"},
		},
		"branch-1",
		UpdateRequest{},
	)

	if err == nil {
		t.Fatal("expected forbidden error")
	}
}
