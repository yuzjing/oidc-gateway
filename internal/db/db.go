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
		employee_id  TEXT PRIMARY KEY,
		name         TEXT NOT NULL,
		department   TEXT NOT NULL,
		password     TEXT NOT NULL,
		fake_email   TEXT NOT NULL,
		role         TEXT NOT NULL,
		status       TEXT NOT NULL,
		allowed_apps TEXT NOT NULL DEFAULT 'openwebui',
		created_at   DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err = database.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("创建用户表失败: %v", err)
	}

	// 幂等平滑迁移：兼容已有旧库自动补全 allowed_apps 列（老用户默认仅放行 openwebui）
	if err := ensureColumnExists(database, "users", "allowed_apps", "TEXT NOT NULL DEFAULT 'openwebui'"); err != nil {
		return nil, fmt.Errorf("迁移 allowed_apps 字段失败: %v", err)
	}

	if adminPassword == "" {
		adminPassword = "admin123"
	}
	hashedAdmin, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("生成管理员密码哈希失败: %v", err)
	}

	initAdminSQL := `
	INSERT OR IGNORE INTO users (employee_id, name, department, password, fake_email, role, status, allowed_apps)
	VALUES ('admin', '超级管理员', 'IT部', ?, 'admin@company.com', 'admin', 'approved', '*');`

	if _, err = database.Exec(initAdminSQL, string(hashedAdmin)); err != nil {
		return nil, fmt.Errorf("预置管理员账号失败: %v", err)
	}

	fmt.Printf("SQLite 数据库初始化成功 (%s)\n", dbPath)
	return database, nil
}

func ensureColumnExists(db *sql.DB, table, column, columnDef string) error {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s);", table))
	if err != nil {
		return err
	}
	defer rows.Close()

	var cid int
	var name, ctype string
	var notnull int
	var dflt sql.NullString
	var pk int

	for rows.Next() {
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s;", table, column, columnDef))
	return err
}
