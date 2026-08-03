// cmd/server/main.go
package main

import (
	"io"
	"log"
	"net/http"

	"oidc-gateway/config"
	"oidc-gateway/internal/db"
	"oidc-gateway/internal/web"
	"os"
)

func main() {

	logFile, err := os.OpenFile("gateway.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		multilWriter := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(multilWriter)
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	}

	cfg := config.LoadConfig()
	log.Println(" 已成功加载配置，公司名称:", cfg.CompanyName)

	// 1. 初始化数据库
	database, err := db.InitDB("oidc.db")
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.Close()

	// 2. 初始化 Repo 和 WebHandler
	userRepo := db.NewUserRepo(database)
	webHandler := web.NewWebHandler(userRepo)

	// 知识点 1：注册 Web 路由
	http.HandleFunc("/login", webHandler.HandleLogin)
	http.HandleFunc("/register", webHandler.HandleRegister)     // 员工登录/申请页
	http.HandleFunc("/admin", webHandler.HandleAdmin)           // 管理员审批后台
	http.HandleFunc("/admin/approve", webHandler.HandleApprove) // 审批动作处理
	http.HandleFunc("/admin/login", webHandler.HandleAdminLogin)
	http.HandleFunc("/admin/logout", webHandler.HandleAdminLogout)
	http.HandleFunc("/admin/delete", webHandler.HandleDelete)
	http.HandleFunc("/.well-known/openid-configuration", webHandler.HandleOIDCDiscovery)
	http.HandleFunc("/oauth/authorize", webHandler.HandleOIDCAuthorize)
	http.HandleFunc("/oauth/token", webHandler.HandleOIDCToken)
	http.HandleFunc("/oauth/userinfo", webHandler.HandleOIDCUserInfo)
	http.HandleFunc("/.well-known/jwks.json", webHandler.HandleJWKS)
	http.HandleFunc("/change-password", webHandler.HandleChangePassword)

	// 根路径默认重定向到 /login
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	})

	// 启动 HTTP Web 服务，监听 3090 端口
	log.Println(" Web 服务已启动，访问地址:")
	log.Println(" 👉 员工登录申请页: http://localhost:3090/login")
	log.Println(" 👉 管理员审批后台: http://localhost:3090/admin")

	err = http.ListenAndServe(":"+cfg.Port, loggingMiddleware(http.DefaultServeMux))
	if err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[HTTP] %s %s (来自 IP: %s)\n", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r) // 放行去处理真正的页面
	})
}
