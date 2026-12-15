package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func InitDB(dbPath, adminPassword string) (*sql.DB, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0750); err != nil {
			return nil, fmt.Errorf("创建数据库目录 %s 失败: %v", dir, err)
		}
	}

	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("database connection error: %v", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		employee_id TEXT PRIMARY KEY,
		name        TEXT NOT NULL,
		department  TEXT NOT NULL,
		password    TEXT NOT NULL,
		fake_email  TEXT NOT NULL,
		role        TEXT NOT NULL,
		status      TEXT NOT NULL,
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err = database.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("创建用户表失败: %v", err)
	}

	if adminPassword == "" {
		adminPassword = "admin123"
	}
	hashedAdmin, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("生成管理员密码哈希失败: %v", err)
	}

	initAdminSQL := `
	INSERT OR IGNORE INTO users (employee_id, name, department, password, fake_email, role, status)
	VALUES ('admin', '超级管理员', 'IT部', ?, 'admin@company.com', 'admin', 'approved');`

	if _, err = database.Exec(initAdminSQL, string(hashedAdmin)); err != nil {
		return nil, fmt.Errorf("预置管理员账号失败: %v", err)
	}

	fmt.Printf("SQLite 数据库初始化成功 (%s)\n", dbPath)
	return database, nil
}
