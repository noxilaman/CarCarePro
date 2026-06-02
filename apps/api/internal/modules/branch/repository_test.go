package branch

import (
	"testing"
	"time"

	"carcarepro/apps/api/internal/modules/company"
	"carcarepro/apps/api/internal/pagination"
	"carcarepro/apps/api/internal/testsupport"
	"gorm.io/gorm"
)

func TestGormRepositoryListScopesByCompanyBranchIDsAndSearch(t *testing.T) {
	db := testsupport.MySQLTx(t)
	repo := NewRepository(db)

	seedBranchRepositoryCompanies(t, db)
	seedBranchRepositoryBranches(t, db)

	branches, total, err := repo.List(
		ListFilters{
			CompanyID: "00000000-0000-4000-8000-200000000001",
			BranchIDs: []string{
				"00000000-0000-4000-8000-200000000101",
			},
			Query: "Rama",
		},
		pagination.Query{Page: 1, PageSize: 20},
	)
	if err != nil {
		t.Fatalf("expected branch list to succeed, got %v", err)
	}
	if total != 1 {
		t.Fatalf("expected total 1, got %d", total)
	}
	if len(branches) != 1 || branches[0].ID != "00000000-0000-4000-8000-200000000101" {
		t.Fatalf("unexpected branches: %+v", branches)
	}
}

func TestGormRepositoryFindByIDScopesByCompany(t *testing.T) {
	db := testsupport.MySQLTx(t)
	repo := NewRepository(db)

	seedBranchRepositoryCompanies(t, db)
	seedBranchRepositoryBranches(t, db)

	_, err := repo.FindByID(
		"00000000-0000-4000-8000-200000000002",
		"00000000-0000-4000-8000-200000000101",
	)
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound for cross-company branch lookup, got %v", err)
	}
}

func TestGormRepositoryCreateUpdateAndDelete(t *testing.T) {
	db := testsupport.MySQLTx(t)
	repo := NewRepository(db)

	seedBranchRepositoryCompanies(t, db)

	created, err := repo.Create(Branch{
		ID:        "00000000-0000-4000-8000-200000000199",
		CompanyID: "00000000-0000-4000-8000-200000000001",
		Name:      "New Branch",
	})
	if err != nil {
		t.Fatalf("expected branch create to succeed, got %v", err)
	}

	created.Name = "New Branch Updated"
	updated, err := repo.Update(created)
	if err != nil {
		t.Fatalf("expected branch update to succeed, got %v", err)
	}
	if updated.Name != "New Branch Updated" {
		t.Fatalf("expected updated branch name, got %q", updated.Name)
	}

	if err := repo.Delete(updated); err != nil {
		t.Fatalf("expected branch delete to succeed, got %v", err)
	}

	_, err = repo.FindByID(updated.CompanyID, updated.ID)
	if err != ErrNotFound {
		t.Fatalf("expected deleted branch to be hidden, got %v", err)
	}
}

func seedBranchRepositoryCompanies(t *testing.T, db *gorm.DB) {
	t.Helper()

	companies := []company.Company{
		{
			ID:   "00000000-0000-4000-8000-200000000001",
			Name: "Repository Test Company One",
		},
		{
			ID:   "00000000-0000-4000-8000-200000000002",
			Name: "Repository Test Company Two",
		},
	}
	if err := db.Create(&companies).Error; err != nil {
		t.Fatalf("failed to seed companies: %v", err)
	}
}

func seedBranchRepositoryBranches(t *testing.T, db *gorm.DB) {
	t.Helper()

	now := time.Now().UTC()
	ramaCode := "RAMA9"
	silomCode := "SILOM"
	otherCode := "RAMA9-OTHER"
	branches := []Branch{
		{
			ID:        "00000000-0000-4000-8000-200000000101",
			CompanyID: "00000000-0000-4000-8000-200000000001",
			Name:      "Rama 9",
			Code:      &ramaCode,
			CreatedAt: now.Add(-2 * time.Hour),
			UpdatedAt: now.Add(-2 * time.Hour),
		},
		{
			ID:        "00000000-0000-4000-8000-200000000102",
			CompanyID: "00000000-0000-4000-8000-200000000001",
			Name:      "Silom",
			Code:      &silomCode,
			CreatedAt: now.Add(-1 * time.Hour),
			UpdatedAt: now.Add(-1 * time.Hour),
		},
		{
			ID:        "00000000-0000-4000-8000-200000000201",
			CompanyID: "00000000-0000-4000-8000-200000000002",
			Name:      "Rama 9 Other Company",
			Code:      &otherCode,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}
	if err := db.Create(&branches).Error; err != nil {
		t.Fatalf("failed to seed branches: %v", err)
	}
}
