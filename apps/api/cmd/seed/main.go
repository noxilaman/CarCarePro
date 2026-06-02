package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"

	"carcarepro/apps/api/internal/config"
)

const (
	seedCompanyID = "00000000-0000-4000-8000-000000000001"
	seedBranchID  = "00000000-0000-4000-8000-000000000101"
	seedOwnerID   = "00000000-0000-4000-8000-000000001001"
)

func main() {
	cfg := config.Load()

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	if err := seed(db); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	log.Printf("seeded company=%s branch=%s owner=%s", seedCompanyID, seedBranchID, seedOwnerID)
}

func seed(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	statements := []string{
		`INSERT INTO companies (id, name, legal_name, phone, email)
		 VALUES (?, 'Car Care Pro', 'Car Care Pro Co., Ltd.', '021234567', 'owner@example.com')
		 ON DUPLICATE KEY UPDATE
		   name = VALUES(name),
		   legal_name = VALUES(legal_name),
		   phone = VALUES(phone),
		   email = VALUES(email),
		   deleted_at = NULL`,
		`INSERT INTO branches (id, company_id, name, code, phone, address)
		 VALUES (?, ?, 'Rama 9', 'BKK-R9', '021234567', 'Bangkok')
		 ON DUPLICATE KEY UPDATE
		   name = VALUES(name),
		   code = VALUES(code),
		   phone = VALUES(phone),
		   address = VALUES(address),
		   deleted_at = NULL`,
		`INSERT INTO users (id, company_id, name, email, phone, role, password_hash, is_active)
		 VALUES (?, ?, 'Owner Demo', 'owner@example.com', '0812345678', 'company_owner', 'dev_seed_password_hash_placeholder', TRUE)
		 ON DUPLICATE KEY UPDATE
		   name = VALUES(name),
		   phone = VALUES(phone),
		   role = VALUES(role),
		   is_active = TRUE,
		   deleted_at = NULL`,
		`INSERT IGNORE INTO user_branch_permissions (user_id, branch_id)
		 VALUES (?, ?)`,
	}

	args := [][]any{
		{seedCompanyID},
		{seedBranchID, seedCompanyID},
		{seedOwnerID, seedCompanyID},
		{seedOwnerID, seedBranchID},
	}

	for i, statement := range statements {
		if _, err := tx.Exec(statement, args[i]...); err != nil {
			return err
		}
	}

	return tx.Commit()
}
