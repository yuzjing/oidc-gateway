// internal/web/handler.go
package web

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"oidc-gateway/config"
	"oidc-gateway/internal/db"
	"oidc-gateway/internal/wechat"
)

// web struct

type WebHandler struct {
	userRepo     *db.UserRepo
	wechatClient *wechat.Client
}

func NewWebHandler(repo *db.UserRepo, wechatClient *wechat.Client) *WebHandler {
	return &WebHandler{
		userRepo:     repo,
		wechatClient: wechatClient,
	}
}

func (h *WebHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {

	employeeID := r.FormValue("employee_id")
	password := r.FormValue("password")
	redirectURI := r.FormValue("redirect_uri")
	if redirectURI == "" {
		redirectURI = r.URL.Query().Get("redirect_uri")
	}

	state := r.FormValue("state")
	if state == "" {
		state = r.URL.Query().Get("state")
	}

	nonce := r.FormValue("nonce")
	if nonce == "" {
		nonce = r.URL.Query().Get("nonce")
	}

	if r.Method == http.MethodGet {

		cookie, err := r.Cookie("user_session")
		if err == nil && cookie.Value != "" && redirectURI != "" {
			// 如果 Cookie 里的工号存在且已审核，免输密码，自动带着 Code 跳回 Open WebUI
			user, _ := h.userRepo.GetByEmployeeID(cookie.Value)
			if user != nil && user.Status == "approved" {
				code := "code_" + user.EmployeeID
				authCodes[code] = AuthData{EmployeeID: user.EmployeeID, Nonce: nonce}
				targetURL := redirectURI + "?code=" + code + "&state=" + state
				http.Redirect(w, r, targetURL, http.StatusFound)
				return
			}
		}

		// 原生写法渲染登录页
		tmpl, _ := template.New("login").Parse(LoginHTML)
		tmpl.Execute(w, map[string]string{
			"CompanyName": config.Global.CompanyName,
			"RedirectURI": redirectURI,
			"State":       state,
			"Nonce":       nonce,
		})
		return

	}

	user, err := h.userRepo.GetByEmployeeID(employeeID)

	if err != nil {
		log.Printf("[Error] 登录查询数据库失败: %v\n", err)
		http.Error(w, "数据库查询失败", http.StatusInternalServerError)
		return
	}

	if user == nil {
		tmpl, _ := template.New("login").Parse(LoginHTML)
		tmpl.Execute(w, map[string]string{
			"ErrorMsg":    "该工号尚未注册，请先点击下方按钮提交注册申请！",
			"RedirectURI": redirectURI,
			"State":       state,
		})
		return
	}

	if user.Password != password {
		tmpl, _ := template.New("login").Parse(LoginHTML)
		tmpl.Execute(w, map[string]string{
			"ErrorMsg":    "密码错误，请重新输入！",
			"RedirectURI": redirectURI,
			"State":       state,
		})
		return
	}

	if user.Status == "pending" {
		log.Printf("[USER] 工号 %s (%s) 尝试登录，但账号待审核\n", user.EmployeeID, user.Name)

		tmpl, _ := template.New("status").Parse(StatusHTML)
		tmpl.Execute(w, user)
		return
	}

	if user.Status == "approved" {
		// 场景 A：从 Open WebUI 跳过来的 (带有 redirect_uri)，带上 Code 跳回去
		log.Printf("[USER] 工号 %s (%s) 登录成功！\n", user.EmployeeID, user.Name)

		http.SetCookie(w, &http.Cookie{
			Name:     "user_session",
			Value:    user.EmployeeID,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   3600,
		})

		if redirectURI != "" {
			code := "code_" + user.EmployeeID
			authCodes[code] = AuthData{
				EmployeeID: user.EmployeeID,
				Nonce:      nonce,
			}
			targetURL := redirectURI + "?code=" + code + "&state=" + state
			http.Redirect(w, r, targetURL, http.StatusFound)
			return
		}

		// 自动重定向到 Open WebUI 的单点登录调起地址
		openwebuiSSO := "http://192.168.17.220:3080/oauth/oidc/login"
		http.Redirect(w, r, openwebuiSSO, http.StatusFound)
		return
	}

	tmpl, _ := template.New("login").Parse(LoginHTML)
	tmpl.Execute(w, map[string]string{
		"ErrorMsg":    "账号状态异常，请联系管理员",
		"RedirectURI": redirectURI,
		"State":       state,
	})
}

func (h *WebHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.New("register").Parse(RegisterHTML)
		tmpl.Execute(w, nil)
		return
	}

	employeeID := r.FormValue("employee_id")
	name := r.FormValue("name")
	department := r.FormValue("department")
	password := r.FormValue("password")
	existingUser, _ := h.userRepo.GetByEmployeeID(employeeID)

	if existingUser != nil {
		tmpl, _ := template.New("register").Parse(RegisterHTML)
		tmpl.Execute(w, map[string]string{"ErrorMsg": "该工号已经注册过，请直接登录！"})
		return

	}
	fakeEmail := fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain)

	newUser := &db.User{
		EmployeeID: employeeID,
		Name:       name,
		Department: department,
		Password:   password,
		FakeEmail:  fakeEmail,
	}

	err := h.userRepo.CreatePendingUser(newUser)
	if err != nil {
		http.Error(w, "注册申请失败", http.StatusInternalServerError)
		return
	}
	log.Printf("[REGISTER] 新用户提交申请: 工号 %s, 姓名: %s, 部门: %s\n", newUser.EmployeeID, newUser.Name, newUser.Department)

	// 展示状态提示页
	tmpl, _ := template.New("status").Parse(StatusHTML)
	tmpl.Execute(w, newUser)

}

func (h *WebHandler) HandleAdmin(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		tmpl, _ := template.New("admin_login").Parse(AdminLoginHTML)
		tmpl.Execute(w, nil)
		return
	}

	AllUsers, err := h.userRepo.ListAllUsers()
	if err != nil {
		http.Error(w, "获取审核列表失败", http.StatusInternalServerError)
		return
	}

	tmpl, _ := template.New("admin").Parse(AdminHTML)
	tmpl.Execute(w, AllUsers)
}

func (h *WebHandler) HandleApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		employeeID := r.FormValue("employee_id")
		_ = h.userRepo.ApproveUser(employeeID)
		log.Printf("[ADMIN] 管理员通过了工号 %s 的审核申请\n", employeeID)

		http.Redirect(w, r, "/admin", http.StatusFound)
	}
}

var currentAdminToken string

func generateRandomToken() string {

	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isAdminAuthenticated(r *http.Request) bool {
	if currentAdminToken == "" {
		return false
	}

	cookie, err := r.Cookie("admin_session")
	return err == nil && cookie.Value == currentAdminToken
}

func (h *WebHandler) HandleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		password := r.FormValue("password")
		adminUser, _ := h.userRepo.GetByEmployeeID("admin")
		if adminUser != nil && adminUser.Password == password {
			currentAdminToken = generateRandomToken()

			http.SetCookie(w, &http.Cookie{
				Name:     "admin_session",
				Value:    currentAdminToken,
				Path:     "/admin",
				HttpOnly: true,
				MaxAge:   3600,
			})
			http.Redirect(w, r, "/admin", http.StatusFound)
			return
		}

		tmpl, _ := template.New("admin_login").Parse(AdminLoginHTML)
		tmpl.Execute(w, map[string]string{"ErrorMsg": "管理员密码错误！"})
		return

	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleAdminLogout(w http.ResponseWriter, r *http.Request) {
	currentAdminToken = "" // 销毁内存 Token
	http.SetCookie(w, &http.Cookie{
		Name:   "admin_session",
		Value:  "",
		Path:   "/admin",
		MaxAge: -1, // 立即过期
	})
	http.Redirect(w, r, "/admin", http.StatusFound)
}

// ===== 新增：处理删除用户 (/admin/delete) =====
func (h *WebHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	if isAdminAuthenticated(r) && r.Method == http.MethodPost {
		employeeID := r.FormValue("employee_id")
		_ = h.userRepo.DeleteUser(employeeID)
		log.Printf("[ADMIN] 管理员彻底删除了用户工号: %s\n", employeeID)
	}

	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.New("ChangePasswordHTML").Parse(ChangePasswordHTML)
		tmpl.Execute(w, nil)
		return
	}

	employeeID := r.FormValue("employee_id")
	oldPassword := r.FormValue("old_password")
	newPassword := r.FormValue("new_password")

	err := h.userRepo.UpdatePassword(employeeID, oldPassword, newPassword)
	if err != nil {
		tmpl, _ := template.New("change_password").Parse(ChangePasswordHTML)
		tmpl.Execute(w, map[string]string{"ErrosMsg": err.Error()})
		return

	}
	log.Printf("[USER] 工号 %s 修改密码成功！\n", employeeID)

	tmpl, _ := template.New("change_password").Parse(ChangePasswordHTML)
	tmpl.Execute(w, map[string]string{"SuccessMsg": "密码修改成功！请使用新密码重新登录。"})
}
