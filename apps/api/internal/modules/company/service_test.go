package company

import (
	"testing"

	"carcarepro/apps/api/internal/authctx"
)

type fakeCompanyRepo struct {
	company Company
}

func (r fakeCompanyRepo) FindByID(id string) (Company, error) {
	if r.company.ID != id {
		return Company{}, ErrNotFound
	}
	return r.company, nil
}

func (r fakeCompanyRepo) Update(company Company) (Company, error) {
	return company, nil
}

func TestGetCurrentUsesActorCompany(t *testing.T) {
	service := NewService(fakeCompanyRepo{
		company: Company{ID: "company-1", Name: "Car Care Pro"},
	})

	res, err := service.GetCurrent(authctx.Actor{CompanyID: "company-1", Role: authctx.RoleBranchManager})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res.ID != "company-1" {
		t.Fatalf("expected company-1, got %q", res.ID)
	}
}

func TestUpdateCurrentRequiresCompanyOwner(t *testing.T) {
	service := NewService(fakeCompanyRepo{
		company: Company{ID: "company-1", Name: "Car Care Pro"},
	})

	_, err := service.UpdateCurrent(
		authctx.Actor{CompanyID: "company-1", Role: authctx.RoleBranchManager},
		UpdateRequest{},
	)

	if err == nil {
		t.Fatal("expected forbidden error")
	}
}
