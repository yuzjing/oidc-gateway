package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func InitDB(dbPath string) (*sql.DB, error) {
	databse, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("Database connection error: %v", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
			employee_id TEXT PRIMARY KEY,
			name 		TEXT NOT NULL,
			department  TEXT NOT NULL,
			password    TEXT NOT NULL,
			fake_email  TEXT NOT NULL,
			role    	TEXT NOT NULL,
			status 		TEXT NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = databse.Exec(createTableSQL)

	initAdminSQL := `
	INSERT OR IGNORE INTO users (employee_id, name, department, password, fake_email, role, status)
	VALUES ('admin', '超级管理员', 'IT部', 'admin123', 'admin@company.local', 'admin', 'approved');`

	_, err = databse.Exec(initAdminSQL)
	if err != nil {
		return nil, fmt.Errorf("预置管理员账号失败: %v", err)
	}

	fmt.Println(" SQLite 数据库初始化成功（已自动预置 admin 管理员账号）！")
	return databse, nil

}
