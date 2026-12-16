package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	EmployeeID  string `json:"employee_id"`
	Name        string `json:"name"`
	Department  string `json:"department"`
	Password    string `json:"password"`
	FakeEmail   string `json:"fake_email"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	AllowedApps string `json:"allowed_apps"`
}

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(database *sql.DB) *UserRepo {
	return &UserRepo{db: database}
}

func hashPassword(raw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// VerifyPassword 校验密码，并自动把历史明文密码平滑升级为 bcrypt 哈希
func (r *UserRepo) VerifyPassword(u *User, inputPassword string) bool {
	if u == nil {
		return false
	}
	if strings.HasPrefix(u.Password, "$2a$") || strings.HasPrefix(u.Password, "$2b$") || strings.HasPrefix(u.Password, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(inputPassword)) == nil
	}
	if u.Password == inputPassword {
		if hashed, err := hashPassword(inputPassword); err == nil {
			_, _ = r.db.Exec(`UPDATE users SET password = ? WHERE employee_id = ?`, hashed, u.EmployeeID)
			u.Password = hashed
		}
		return true
	}
	return false
}

// CreatePendingUser 新注册用户默认 allowed_apps 为空，待管理员审批并授权
func (r *UserRepo) CreatePendingUser(u *User) error {
	hashed, err := hashPassword(u.Password)
	if err != nil {
		return fmt.Errorf("hash password failed: %v", err)
	}
	query := `
	INSERT INTO users (employee_id, name, department, password, fake_email, role, status, allowed_apps)
	VALUES (?, ?, ?, ?, ?, 'user', 'pending', ?);`

	if _, err := r.db.Exec(query, u.EmployeeID, u.Name, u.Department, hashed, u.FakeEmail, u.AllowedApps); err != nil {
		return fmt.Errorf("create user failed: %v", err)
	}
	return nil
}

func (r *UserRepo) GetByEmployeeID(employeeID string) (*User, error) {
	query := `SELECT employee_id, name, department, password, fake_email, role, status, allowed_apps FROM users WHERE employee_id = ?`
	row := r.db.QueryRow(query, employeeID)
	var u User
	err := row.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.Password, &u.FakeEmail, &u.Role, &u.Status, &u.AllowedApps)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) ApproveUser(employeeID string) error {
	_, err := r.db.Exec(`UPDATE users SET status = 'approved' WHERE employee_id = ?`, employeeID)
	return err
}

func (r *UserRepo) UpdateAllowedApps(employeeID, allowedApps string) error {
	if employeeID == "admin" {
		return fmt.Errorf("超级管理员默认拥有全部权限，无需修改")
	}
	_, err := r.db.Exec(`UPDATE users SET allowed_apps = ? WHERE employee_id = ?`, allowedApps, employeeID)
	return err
}

func (r *UserRepo) ListPendingUsers() ([]*User, error) {
	rows, err := r.db.Query(`SELECT employee_id, name, department, fake_email, status, allowed_apps FROM users WHERE status = 'pending'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.FakeEmail, &u.Status, &u.AllowedApps); err != nil {
			return nil, err
		}
		list = append(list, &u)
	}
	return list, rows.Err()
}

func (r *UserRepo) ListAllUsers() ([]*User, error) {
	rows, err := r.db.Query(`SELECT employee_id, name, department, fake_email, role, status, allowed_apps FROM users WHERE employee_id != 'admin' ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.FakeEmail, &u.Role, &u.Status, &u.AllowedApps); err != nil {
			return nil, err
		}
		list = append(list, &u)
	}
	return list, rows.Err()
}

func (r *UserRepo) DeleteUser(employeeID string) error {
	if employeeID == "admin" {
		return fmt.Errorf("不能删除超级管理员账号")
	}
	_, err := r.db.Exec(`DELETE FROM users WHERE employee_id = ?`, employeeID)
	return err
}

func (r *UserRepo) UpdatePassword(employeeID, oldPassword, newPassword string) error {
	u, err := r.GetByEmployeeID(employeeID)
	if err != nil {
		return err
	}
	if !r.VerifyPassword(u, oldPassword) {
		return fmt.Errorf("工号或原密码错误")
	}
	hashed, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`UPDATE users SET password = ? WHERE employee_id = ?`, hashed, employeeID)
	return err
}

func (r *UserRepo) ResetPasswordByAdmin(employeeID, newPassword string) error {
	if employeeID == "admin" {
		return fmt.Errorf("不能重置超级管理员账号密码")
	}
	hashed, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(`UPDATE users SET password = ? WHERE employee_id = ?`, hashed, employeeID)
	return err
}
