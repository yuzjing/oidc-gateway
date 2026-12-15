package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"oidc-gateway/config"
	"oidc-gateway/internal/db"
	"oidc-gateway/internal/web"
	"oidc-gateway/internal/wechat"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	// 容器环境默认仅打到 stdout（方便 K8s/K9s 采集）；仅当显式配置 LOG_FILE 时才同时写文件
	if logPath := os.Getenv("LOG_FILE"); logPath != "" {
		if logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640); err == nil {
			defer logFile.Close()
			log.SetOutput(io.MultiWriter(os.Stdout, logFile))
		}
	}

	cfg := config.LoadConfig()
	log.Printf("已成功加载配置 | 公司: %s | 已注册应用数: %d\n", cfg.CompanyName, len(cfg.Apps))

	// 1. 初始化数据库（路径与初始密码均从配置读取）
	database, err := db.InitDB(cfg.DBPath, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.Close()

	wechatClient := wechat.NewClient(cfg.WeChatCorpID, cfg.WeChatCorpSecret)

	// 2. 初始化 Repo 和 WebHandler
	userRepo := db.NewUserRepo(database)
	webHandler := web.NewWebHandler(userRepo, wechatClient)

	// 3. 注册路由
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	http.HandleFunc("/portal", webHandler.HandlePortal)
	http.HandleFunc("/login", webHandler.HandleLogin)
	http.HandleFunc("/logout", webHandler.HandleLogout)
	http.HandleFunc("/register", webHandler.HandleRegister)
	http.HandleFunc("/admin", webHandler.HandleAdmin)
	http.HandleFunc("/admin/approve", webHandler.HandleApprove)
	http.HandleFunc("/admin/login", webHandler.HandleAdminLogin)
	http.HandleFunc("/admin/logout", webHandler.HandleAdminLogout)
	http.HandleFunc("/admin/delete", webHandler.HandleDelete)
	http.HandleFunc("/admin/reset-password", webHandler.HandleResetPassword)
	http.HandleFunc("/forgot-password", webHandler.HandleForgotPassword)
	http.HandleFunc("/change-password", webHandler.HandleChangePassword)
	http.HandleFunc("/wechat/login", webHandler.HandleWeChatLogin)

	// OIDC 核心端点
	http.HandleFunc("/.well-known/openid-configuration", webHandler.HandleOIDCDiscovery)
	http.HandleFunc("/.well-known/jwks.json", webHandler.HandleJWKS)
	http.HandleFunc("/oauth/authorize", webHandler.HandleOIDCAuthorize)
	http.HandleFunc("/oauth/token", webHandler.HandleOIDCToken)
	http.HandleFunc("/oauth/userinfo", webHandler.HandleOIDCUserInfo)

	// 根路径默认进入统一应用门户（未登录自动跳 /login）
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/portal", http.StatusFound)
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           loggingMiddleware(http.DefaultServeMux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("统一认证门户已启动 (监听 :%s, Issuer: %s)...\n", cfg.Port, cfg.PublicIssuer)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务启动失败: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("收到退出信号，正在优雅关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("服务关闭报错: %v\n", err)
	}
	log.Println("服务已安全退出！")
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			log.Printf("[HTTP] %s %s\n", r.Method, r.URL.Path)
		}
		next.ServeHTTP(w, r)
	})
}
