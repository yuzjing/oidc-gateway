package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"oidc-gateway/config"
	"oidc-gateway/internal/db"
	"oidc-gateway/internal/wechat"
	"strconv"
	"strings"
	"sync"
	"time"
)

const userSessionCookieName = "oidc_gw_session"

type AdminPageData struct {
	ResetSuccess string
	ResetError   string
	Users        []*db.User
	Apps         []config.OIDCApp
}

type PortalPageData struct {
	CompanyName string
	User        *db.User
	Apps        []config.OIDCApp
	IsAdmin     bool
}

type ForbiddenPageData struct {
	CompanyName string
	User        *db.User
	AppName     string
	AppID       string
}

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

// ---------- 权限校验核心函数 ----------

func canAccessApp(user *db.User, app config.OIDCApp) bool {
	if user == nil || user.Status != "approved" {
		return false
	}
	if strings.EqualFold(user.Role, "admin") {
		return true
	}
	if app.RequiredRole != "" && !strings.EqualFold(user.Role, app.RequiredRole) {
		return false
	}
	for _, item := range strings.Split(user.AllowedApps, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed == "*" || (trimmed != "" && trimmed == app.ID) {
			return true
		}
	}
	return false
}

// ---------- 会话签名工具（防 Cookie 篡改） ----------

func signUserSession(employeeID string, ttl time.Duration) string {
	exp := time.Now().Add(ttl).Unix()
	payload := fmt.Sprintf("%s|%d", employeeID, exp)
	mac := hmac.New(sha256.New, []byte(config.Global.JWTSecret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return payload + "|" + sig
}

func verifyUserSession(cookieVal string) (string, bool) {
	parts := strings.Split(cookieVal, "|")
	if len(parts) != 3 {
		return "", false
	}
	employeeID, expStr, sig := parts[0], parts[1], parts[2]
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	payload := employeeID + "|" + expStr
	mac := hmac.New(sha256.New, []byte(config.Global.JWTSecret))
	mac.Write([]byte(payload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return "", false
	}
	return employeeID, true
}

func buildCallbackURL(redirectURI, code, state string) (string, error) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("code", code)
	if state != "" {
		q.Set("state", state)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func renderForbidden(w http.ResponseWriter, user *db.User, app config.OIDCApp) {
	w.WriteHeader(http.StatusForbidden)
	tmpl, _ := template.New("forbidden").Parse(ForbiddenHTML)
	_ = tmpl.Execute(w, ForbiddenPageData{
		CompanyName: config.Global.CompanyName,
		User:        user,
		AppName:     app.Name,
		AppID:       app.ID,
	})
}

// ---------- 登录、门户与登出 ----------

func (h *WebHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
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
	clientID := r.FormValue("client_id")
	if clientID == "" {
		clientID = r.URL.Query().Get("client_id")
	}

	var targetApp config.OIDCApp
	var hasTargetApp bool
	if redirectURI != "" {
		app, ok := matchAppByRedirectURI(redirectURI)
		if !ok {
			http.Error(w, "非法的回调地址 redirect_uri", http.StatusBadRequest)
			return
		}
		if clientID != "" && clientID != app.ID {
			if explicitApp, ok := findAppByID(clientID); ok {
				app = explicitApp
			} else {
				http.Error(w, "非法的 client_id", http.StatusBadRequest)
				return
			}
		}
		clientID = app.ID
		targetApp = app
		hasTargetApp = true
	}

	if r.Method == http.MethodGet {
		if cookie, err := r.Cookie(userSessionCookieName); err == nil {
			if empID, ok := verifyUserSession(cookie.Value); ok {
				user, _ := h.userRepo.GetByEmployeeID(empID)
				if user != nil && user.Status == "approved" {
					if hasTargetApp {
						// 防线 2（已登录静默跳转拦截）：无权则直接拒绝发 code
						if !canAccessApp(user, targetApp) {
							log.Printf("[AUTHZ] 拦截未授权访问: 工号=%s 目标应用=%s\n", user.EmployeeID, targetApp.ID)
							renderForbidden(w, user, targetApp)
							return
						}
						code := issueAuthCode(user.EmployeeID, nonce, clientID)
						targetURL, err := buildCallbackURL(redirectURI, code, state)
						if err != nil {
							http.Error(w, "回调地址异常", http.StatusBadRequest)
							return
						}
						http.Redirect(w, r, targetURL, http.StatusFound)
						return
					}
					http.Redirect(w, r, "/portal", http.StatusFound)
					return
				}
			}
		}

		tmpl, _ := template.New("login").Parse(LoginHTML)
		_ = tmpl.Execute(w, map[string]string{
			"CompanyName": config.Global.CompanyName,
			"RedirectURI": redirectURI,
			"State":       state,
			"Nonce":       nonce,
			"ClientID":    clientID,
		})
		return
	}

	employeeID := strings.TrimSpace(r.FormValue("employee_id"))
	password := r.FormValue("password")

	user, err := h.userRepo.GetByEmployeeID(employeeID)
	if err != nil {
		log.Printf("[Error] 登录查询数据库失败: %v\n", err)
		http.Error(w, "数据库查询失败", http.StatusInternalServerError)
		return
	}

	renderError := func(msg string) {
		tmpl, _ := template.New("login").Parse(LoginHTML)
		_ = tmpl.Execute(w, map[string]string{
			"CompanyName": config.Global.CompanyName,
			"ErrorMsg":    msg,
			"RedirectURI": redirectURI,
			"State":       state,
			"Nonce":       nonce,
			"ClientID":    clientID,
		})
	}

	if user == nil {
		renderError("该工号尚未注册，请先点击下方按钮提交注册申请！")
		return
	}
	if !h.userRepo.VerifyPassword(user, password) {
		renderError("密码错误，请重新输入！")
		return
	}
	if user.Status == "pending" {
		log.Printf("[USER] 工号 %s (%s) 尝试登录，但账号待审核\n", user.EmployeeID, user.Name)
		tmpl, _ := template.New("status").Parse(StatusHTML)
		_ = tmpl.Execute(w, user)
		return
	}
	if user.Status != "approved" {
		renderError("账号状态异常，请联系管理员")
		return
	}

	log.Printf("[USER] 工号 %s (%s) 登录成功！\n", user.EmployeeID, user.Name)

	http.SetCookie(w, &http.Cookie{
		Name:     userSessionCookieName,
		Value:    signUserSession(user.EmployeeID, 2*time.Hour),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7200,
	})

	if hasTargetApp {
		// 防线 2（表单登录跳转拦截）：无权则保留登录态但拒绝跳进目标系统
		if !canAccessApp(user, targetApp) {
			log.Printf("[AUTHZ] 拦截未授权访问: 工号=%s 目标应用=%s\n", user.EmployeeID, targetApp.ID)
			renderForbidden(w, user, targetApp)
			return
		}
		code := issueAuthCode(user.EmployeeID, nonce, clientID)
		targetURL, err := buildCallbackURL(redirectURI, code, state)
		if err != nil {
			http.Error(w, "回调地址异常", http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, targetURL, http.StatusFound)
		return
	}

	http.Redirect(w, r, "/portal", http.StatusFound)
}

func (h *WebHandler) HandlePortal(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(userSessionCookieName)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	empID, ok := verifyUserSession(cookie.Value)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	user, err := h.userRepo.GetByEmployeeID(empID)
	if err != nil || user == nil || user.Status != "approved" {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	// 防线 1：门户只展示该员工有权限看到的系统卡片
	var visibleApps []config.OIDCApp
	for _, app := range config.Global.Apps {
		if canAccessApp(user, app) {
			visibleApps = append(visibleApps, app)
		}
	}

	tmpl, _ := template.New("portal").Parse(PortalHTML)
	_ = tmpl.Execute(w, PortalPageData{
		CompanyName: config.Global.CompanyName,
		User:        user,
		Apps:        visibleApps,
		IsAdmin:     strings.EqualFold(user.Role, "admin"),
	})
}

func (h *WebHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     userSessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/login", http.StatusFound)
}

func (h *WebHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.New("register").Parse(RegisterHTML)
		_ = tmpl.Execute(w, nil)
		return
	}

	employeeID := strings.TrimSpace(r.FormValue("employee_id"))
	name := strings.TrimSpace(r.FormValue("name"))
	department := strings.TrimSpace(r.FormValue("department"))
	password := r.FormValue("password")

	if employeeID == "" || name == "" || password == "" {
		tmpl, _ := template.New("register").Parse(RegisterHTML)
		_ = tmpl.Execute(w, map[string]string{"ErrorMsg": "请完整填写所有必填信息！"})
		return
	}

	existingUser, _ := h.userRepo.GetByEmployeeID(employeeID)
	if existingUser != nil {
		tmpl, _ := template.New("register").Parse(RegisterHTML)
		_ = tmpl.Execute(w, map[string]string{"ErrorMsg": "该工号已经注册过，请直接登录！"})
		return
	}

	newUser := &db.User{
		EmployeeID:  employeeID,
		Name:        name,
		Department:  department,
		Password:    password,
		FakeEmail:   fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain),
		AllowedApps: "", // 新注册账号默认不开放系统，由管理员在后台勾选授权
	}

	if err := h.userRepo.CreatePendingUser(newUser); err != nil {
		http.Error(w, "注册申请失败", http.StatusInternalServerError)
		return
	}
	log.Printf("[REGISTER] 新用户提交申请: 工号 %s, 姓名: %s, 部门: %s\n", newUser.EmployeeID, newUser.Name, newUser.Department)

	tmpl, _ := template.New("status").Parse(StatusHTML)
	_ = tmpl.Execute(w, newUser)
}

// ---------- 管理员后台逻辑 ----------

var (
	currentAdminToken string
	adminTokenMu      sync.RWMutex
)

func generateRandomToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isAdminAuthenticated(r *http.Request) bool {
	adminTokenMu.RLock()
	tok := currentAdminToken
	adminTokenMu.RUnlock()
	if tok == "" {
		return false
	}
	cookie, err := r.Cookie("admin_session")
	return err == nil && cookie.Value == tok
}

func (h *WebHandler) HandleAdmin(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		tmpl, _ := template.New("admin_login").Parse(AdminLoginHTML)
		_ = tmpl.Execute(w, nil)
		return
	}

	allUsers, err := h.userRepo.ListAllUsers()
	if err != nil {
		log.Printf("[Error] 获取用户列表失败: %v\n", err)
		http.Error(w, "获取审核列表失败", http.StatusInternalServerError)
		return
	}

	tmpl, _ := template.New("admin").Parse(AdminHTML)
	_ = tmpl.Execute(w, AdminPageData{
		ResetSuccess: r.URL.Query().Get("success"),
		ResetError:   r.URL.Query().Get("error"),
		Users:        allUsers,
		Apps:         config.Global.Apps,
	})
}

func (h *WebHandler) HandleApprove(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		http.Error(w, "未授权操作", http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost {
		employeeID := r.FormValue("employee_id")
		_ = h.userRepo.ApproveUser(employeeID)
		log.Printf("[ADMIN] 管理员通过了工号 %s 的审核申请\n", employeeID)
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleUpdateApps(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		http.Error(w, "未授权操作", http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("表单解析失败"), http.StatusFound)
		return
	}

	employeeID := strings.TrimSpace(r.FormValue("employee_id"))
	selected := r.Form["apps"]

	var clean []string
	for _, s := range selected {
		s = strings.TrimSpace(s)
		if s == "*" {
			clean = []string{"*"}
			break
		}
		if _, ok := findAppByID(s); ok {
			clean = append(clean, s)
		}
	}
	allowedStr := strings.Join(clean, ",")

	if err := h.userRepo.UpdateAllowedApps(employeeID, allowedStr); err != nil {
		http.Redirect(w, r, "/admin?error="+url.QueryEscape("授权更新失败："+err.Error()), http.StatusFound)
		return
	}
	log.Printf("[ADMIN] 更新工号 %s 授权系统为: [%s]\n", employeeID, allowedStr)
	http.Redirect(w, r, "/admin?success="+url.QueryEscape("工号 ["+employeeID+"] 的系统权限已更新！"), http.StatusFound)
}

func (h *WebHandler) HandleAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		password := r.FormValue("password")
		adminUser, _ := h.userRepo.GetByEmployeeID("admin")
		if adminUser != nil && h.userRepo.VerifyPassword(adminUser, password) {
			tok := generateRandomToken()
			adminTokenMu.Lock()
			currentAdminToken = tok
			adminTokenMu.Unlock()

			http.SetCookie(w, &http.Cookie{
				Name:     "admin_session",
				Value:    tok,
				Path:     "/admin",
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   3600,
			})
			http.Redirect(w, r, "/admin", http.StatusFound)
			return
		}

		tmpl, _ := template.New("admin_login").Parse(AdminLoginHTML)
		_ = tmpl.Execute(w, map[string]string{"ErrorMsg": "管理员密码错误！"})
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleAdminLogout(w http.ResponseWriter, r *http.Request) {
	adminTokenMu.Lock()
	currentAdminToken = ""
	adminTokenMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:   "admin_session",
		Value:  "",
		Path:   "/admin",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleDelete(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		http.Error(w, "未授权操作", http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost {
		employeeID := r.FormValue("employee_id")
		_ = h.userRepo.DeleteUser(employeeID)
		log.Printf("[ADMIN] 管理员彻底删除了用户工号: %s\n", employeeID)
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (h *WebHandler) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, _ := template.New("ChangePasswordHTML").Parse(ChangePasswordHTML)
		_ = tmpl.Execute(w, nil)
		return
	}

	employeeID := strings.TrimSpace(r.FormValue("employee_id"))
	oldPassword := r.FormValue("old_password")
	newPassword := r.FormValue("new_password")

	err := h.userRepo.UpdatePassword(employeeID, oldPassword, newPassword)
	if err != nil {
		tmpl, _ := template.New("change_password").Parse(ChangePasswordHTML)
		_ = tmpl.Execute(w, map[string]string{"ErrorMsg": err.Error()})
		return
	}
	log.Printf("[USER] 工号 %s 修改密码成功！\n", employeeID)

	tmpl, _ := template.New("change_password").Parse(ChangePasswordHTML)
	_ = tmpl.Execute(w, map[string]string{"SuccessMsg": "密码修改成功！请使用新密码重新登录。"})
}

func (h *WebHandler) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	tmpl, _ := template.New("forgot_password").Parse(ForgotPasswordHTML)
	_ = tmpl.Execute(w, nil)
}

func (h *WebHandler) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	if !isAdminAuthenticated(r) {
		http.Redirect(w, r, "/admin", http.StatusFound)
		return
	}

	if r.Method == http.MethodPost {
		employeeID := r.FormValue("employee_id")
		newPassword := r.FormValue("new_password")

		if newPassword == "" {
			http.Redirect(w, r, "/admin?error="+url.QueryEscape("密码不能为空"), http.StatusFound)
			return
		}
		if err := h.userRepo.ResetPasswordByAdmin(employeeID, newPassword); err != nil {
			http.Redirect(w, r, "/admin?error="+url.QueryEscape("重置失败："+err.Error()), http.StatusFound)
			return
		}

		log.Printf("[ADMIN] 已重置工号 %s 的密码\n", employeeID)
		http.Redirect(w, r, "/admin?success="+url.QueryEscape("工号 ["+employeeID+"] 的密码已重置成功！"), http.StatusFound)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusFound)
}
