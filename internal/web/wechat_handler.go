// internal/web/wechat_handler.go
package web

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"oidc-gateway/config"
	"oidc-gateway/internal/db"
)

// 处理企业微信应用免密登录 (/wechat/login)
func (h *WebHandler) HandleWeChatLogin(w http.ResponseWriter, r *http.Request) {

	if !config.Global.EnableWeChat {
		log.Println("[WeChat] 企业微信集成功能未启用，已拦截请求")
		http.Error(w, "企业微信集成功能当前已禁用，请使用工号密码登录", http.StatusForbidden)
		return
	}

	// 1. 获取企微重定向发过来的临时授权码 code
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "缺少企业微信授权码 code", http.StatusBadRequest)
		return
	}

	// 2. 调用企微 API：秒级自动查出 (工号, 真实姓名, 部门)
	wechatUser, err := h.wechatClient.GetUserInfoByCode(code)
	if err != nil {
		log.Printf("[WeChat Error] 企微鉴权失败: %v\n", err)
		http.Error(w, "企业微信身份识别失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("[WeChat] 企微识别成功: 工号 %s, 姓名: %s, 部门: %s\n", wechatUser.EmployeeID, wechatUser.Name, wechatUser.Department)

	// 3. 查 SQLite 数据库看用户是否存在
	user, err := h.userRepo.GetByEmployeeID(wechatUser.EmployeeID)
	if err != nil {
		http.Error(w, "数据库错误", http.StatusInternalServerError)
		return
	}

	// 场景 A：如果用户不存在，自动使用企微返回的姓名和部门提交注册申请！
	if user == nil {
		fakeEmail := fmt.Sprintf("%s@%s", wechatUser.EmployeeID, config.Global.FakeEmailDomain)
		newUser := &db.User{
			EmployeeID: wechatUser.EmployeeID,
			Name:       wechatUser.Name,
			Department: wechatUser.Department,
			Password:   "wechat_sso_auto_pwd",
			FakeEmail:  fakeEmail,
		}

		err := h.userRepo.CreatePendingUser(newUser)
		if err != nil {
			log.Printf("[Error] 企微用户自动注册失败: %v\n", err)
			http.Error(w, "自动创建待审核用户失败", http.StatusInternalServerError)
			return
		}

		// 渲染待审核提示页
		tmpl, _ := template.New("status").Parse(StatusHTML)
		tmpl.Execute(w, newUser)
		return
	}

	// 场景 B：如果用户存在但还在待审核状态
	if user.Status == "pending" {
		tmpl, _ := template.New("status").Parse(StatusHTML)
		tmpl.Execute(w, user)
		return
	}

	// 场景 C：如果用户存在且已审核通过 ➔ 自动设置 user_session 免密登录并跳转 Open WebUI！
	if user.Status == "approved" {
		// 1. 设置网关 user_session Cookie 记住登录状态
		http.SetCookie(w, &http.Cookie{
			Name:     "user_session",
			Value:    user.EmployeeID,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   3600,
		})

		// 2. 自动重定向调起 Open WebUI 单点登录！
		openwebuiSSO := fmt.Sprintf("%s/oauth/oidc/login", config.Global.OpenWebUIURL)
		http.Redirect(w, r, openwebuiSSO, http.StatusFound)
		return
	}

	tmpl, _ := template.New("status").Parse(StatusHTML)
	tmpl.Execute(w, user)
}
