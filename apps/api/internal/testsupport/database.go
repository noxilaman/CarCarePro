package testsupport

import (
	"testing"

	"gorm.io/gorm"

	"carcarepro/apps/api/internal/config"
	"carcarepro/apps/api/internal/database"
)

func MySQLTx(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := database.Connect(config.Load())
	if err != nil {
		t.Skipf("skipping database integration test: %v", err)
	}

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("failed to begin test transaction: %v", tx.Error)
	}

	t.Cleanup(func() {
		_ = tx.Rollback().Error
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return tx
}
