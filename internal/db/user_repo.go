package db

import (
	"database/sql"
	"errors"
	"fmt"
)

type User struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Password   string `json:"password"`
	FakeEmail  string `json:"fake_email"`
	Role       string `json:"role"`
	Status     string `json:"status"`
}

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(database *sql.DB) *UserRepo {
	return &UserRepo{db: database}
}

func (r *UserRepo) CreatePendingUser(u *User) error {
	query := `
	INSERT INTO users (
	employee_id, name, department, password, fake_email, role, status)
	VALUES (?, ?, ?, ?, ?, 'user', 'pending');`

	_, err := r.db.Exec(query, u.EmployeeID, u.Name, u.Department, u.Password, u.FakeEmail)
	if err != nil {
		return fmt.Errorf("Create user failed: %v", err)
	}

	return nil
}

func (r *UserRepo) GetByEmployeeID(employeeID string) (*User, error) {
	query := `SELECT employee_id, name, department, password, fake_email, role, status FROM users WHERE employee_id = ? `
	row := r.db.QueryRow(query, employeeID)
	var u User
	err := row.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.Password, &u.FakeEmail, &u.Role, &u.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &u, nil
}

func (r *UserRepo) ApproveUser(employeeID string) error {
	query := `UPDATE users SET status = 'approved' WHERE employee_id = ?`
	_, err := r.db.Exec(query, employeeID)
	return err
}

func (r *UserRepo) ListPendingUsers() ([]*User, error) {
	query := `SELECT employee_id, name, department, fake_email, status FROM users WHERE status = 'pending'`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.FakeEmail, &u.Status); err != nil {
			return nil, err
		}
		list = append(list, &u)
	}
	return list, nil

}

func (r *UserRepo) ListAllUsers() ([]*User, error) {

	query := `SELECT employee_id, name, department, fake_email, role, status FROM users WHERE employee_id != 'admin' ORDER BY created_at DESC`
	rows, err := r.db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []*User

	for rows.Next() {
		var u User

		if err := rows.Scan(&u.EmployeeID, &u.Name, &u.Department, &u.FakeEmail, &u.Role, &u.Status); err != nil {
			return nil, err
		}

		list = append(list, &u)
	}
	return list, nil

}

func (r *UserRepo) DeleteUser(employeeID string) error {
	if employeeID == "admin" {
		return fmt.Errorf("不能删除超级管理员账号")
	}
	query := `DELETE FROM users WHERE employee_id = ?`

	_, err := r.db.Exec(query, employeeID)
	return err
}

func (r *UserRepo) UpdatePassword(employeeID, oldPassword, newPassword string) error {
	query := `UPDATE users SET password = ? WHERE employee_id = ?  AND password = ?`
	res, err := r.db.Exec(query, newPassword, employeeID, oldPassword)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("工号或密码错误")
	}

	return nil

}

// ResetPasswordByAdmin 管理员强制重置用户密码
func (r *UserRepo) ResetPasswordByAdmin(employeeID, newPassword string) error {
	if employeeID == "admin" {
		return fmt.Errorf("不能重置超级管理员账号密码")
	}
	query := `UPDATE users SET password = ? WHERE employee_id = ?`
	_, err := r.db.Exec(query, newPassword, employeeID)
	return err
}
