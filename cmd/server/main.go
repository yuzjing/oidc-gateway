// cmd/server/main.go
package main

import (
	"io"
	"log"
	"net/http"
	"time"

	"context"
	"oidc-gateway/config"
	"oidc-gateway/internal/db"
	"oidc-gateway/internal/web"
	"oidc-gateway/internal/wechat"
	"os"
	"os/signal"
	"syscall"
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

	wechatClient := wechat.NewClient(cfg.WeChatCorpID, cfg.WeChatCorpSecret)

	// 2. 初始化 Repo 和 WebHandler
	userRepo := db.NewUserRepo(database)
	webHandler := web.NewWebHandler(userRepo, wechatClient)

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
	http.HandleFunc("/forgot-password", webHandler.HandleForgotPassword)
	http.HandleFunc("/change-password", webHandler.HandleChangePassword)
	http.HandleFunc("/wechat/login", webHandler.HandleWeChatLogin)
	http.HandleFunc("/admin/reset-password", webHandler.HandleResetPassword)

	// 根路径默认重定向到 /login
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	})

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: loggingMiddleware(http.DefaultServeMux),
	}

	go func() {
		log.Printf("Web服务已启动(监听地址: http://%s:%s)...\n", cfg.HostIP, cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务启动失败： %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println(" 收到退出信号，正在优雅关闭服务并立即释放端口...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 主动关闭监听 Socket 释放端口，并等待当前连接处理完毕
	if err := server.Shutdown(ctx); err != nil {
		log.Printf(" 服务关闭报错: %v\n", err)
	}

	log.Println(" 服务已安全退出，端口已成功释放！")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[HTTP] %s %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
