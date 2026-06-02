package company

import (
	"testing"

	"carcarepro/apps/api/internal/testsupport"
)

func TestGormRepositoryFindByIDAndUpdate(t *testing.T) {
	db := testsupport.MySQLTx(t)
	repo := NewRepository(db)

	company := Company{
		ID:   "00000000-0000-4000-8000-100000000001",
		Name: "Repository Test Company",
	}
	if err := db.Create(&company).Error; err != nil {
		t.Fatalf("failed to seed company: %v", err)
	}

	found, err := repo.FindByID(company.ID)
	if err != nil {
		t.Fatalf("expected company to be found, got %v", err)
	}
	if found.Name != company.Name {
		t.Fatalf("expected name %q, got %q", company.Name, found.Name)
	}

	found.Name = "Repository Test Company Updated"
	updated, err := repo.Update(found)
	if err != nil {
		t.Fatalf("expected company update to succeed, got %v", err)
	}
	if updated.Name != "Repository Test Company Updated" {
		t.Fatalf("expected updated name, got %q", updated.Name)
	}
}

func TestGormRepositoryFindByIDReturnsNotFound(t *testing.T) {
	db := testsupport.MySQLTx(t)
	repo := NewRepository(db)

	_, err := repo.FindByID("00000000-0000-4000-8000-199999999999")
	if err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
