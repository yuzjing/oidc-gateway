package web

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"oidc-gateway/config"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthData struct {
	EmployeeID string
	Nonce      string
	ClientID   string
	ExpiresAt  time.Time
}

var (
	authCodes   = make(map[string]AuthData)
	authCodesMu sync.RWMutex

	rsaOnce    sync.Once
	rsaPrivKey *rsa.PrivateKey
)

const rsaKeyID = "oidc-rs256-key-1"

func ensureRSAKey() *rsa.PrivateKey {
	rsaOnce.Do(func() {
		keyPath := "./oidc_rsa.pem"
		if config.Global != nil && config.Global.RSAKeyPath != "" {
			keyPath = config.Global.RSAKeyPath
		}
		if dir := filepath.Dir(keyPath); dir != "" && dir != "." {
			_ = os.MkdirAll(dir, 0750)
		}

		if data, err := os.ReadFile(keyPath); err == nil {
			if block, _ := pem.Decode(data); block != nil {
				if priv, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
					rsaPrivKey = priv
					return
				}
			}
		}

		priv, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			log.Fatalf("生成 OIDC RSA 密钥失败: %v", err)
		}
		pemBytes := pem.EncodeToMemory(&pem.Block{
			Type:  "RSA PRIVATE KEY",
			Bytes: x509.MarshalPKCS1PrivateKey(priv),
		})
		if err := os.WriteFile(keyPath, pemBytes, 0600); err != nil {
			log.Printf("警告：持久化 RSA 私钥到 %s 失败: %v", keyPath, err)
		}
		rsaPrivKey = priv
	})
	return rsaPrivKey
}

func resolveIssuer(r *http.Request) string {
	if config.Global != nil && config.Global.PublicIssuer != "" {
		return config.Global.PublicIssuer
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if fwdHost := r.Header.Get("X-Forwarded-Host"); fwdHost != "" {
		host = fwdHost
	}
	return scheme + "://" + host
}

func matchAppByRedirectURI(redirectURI string) (config.OIDCApp, bool) {
	if config.Global == nil {
		return config.OIDCApp{}, false
	}
	for _, app := range config.Global.Apps {
		for _, allowed := range app.RedirectURIs {
			if redirectURI == allowed || strings.HasPrefix(redirectURI, allowed+"?") {
				return app, true
			}
		}
	}
	return config.OIDCApp{}, false
}

func findAppByID(clientID string) (config.OIDCApp, bool) {
	if config.Global == nil {
		return config.OIDCApp{}, false
	}
	for _, app := range config.Global.Apps {
		if app.ID == clientID {
			return app, true
		}
	}
	return config.OIDCApp{}, false
}

func issueAuthCode(employeeID, nonce, clientID string) string {
	code := generateRandomToken()
	authCodesMu.Lock()
	authCodes[code] = AuthData{
		EmployeeID: employeeID,
		Nonce:      nonce,
		ClientID:   clientID,
		ExpiresAt:  time.Now().Add(60 * time.Second),
	}
	authCodesMu.Unlock()
	return code
}

func (h *WebHandler) HandleOIDCDiscovery(w http.ResponseWriter, r *http.Request) {
	issuer := resolveIssuer(r)
	discovery := map[string]any{
		"issuer":                                issuer,
		"authorization_endpoint":                issuer + "/oauth/authorize",
		"token_endpoint":                        issuer + "/oauth/token",
		"userinfo_endpoint":                     issuer + "/oauth/userinfo",
		"jwks_uri":                              issuer + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_post", "client_secret_basic"},
		"scopes_supported":                      []string{"openid", "email", "profile", "roles"},
		"claims_supported":                      []string{"sub", "iss", "aud", "name", "email", "email_verified", "roles"},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(discovery)
}

func (h *WebHandler) HandleOIDCAuthorize(w http.ResponseWriter, r *http.Request) {
	redirectURI := r.URL.Query().Get("redirect_uri")
	if redirectURI == "" {
		http.Error(w, "缺少 redirect_uri", http.StatusBadRequest)
		return
	}
	app, ok := matchAppByRedirectURI(redirectURI)
	if !ok {
		http.Error(w, "未授权的 redirect_uri，请检查 config.toml 配置", http.StatusBadRequest)
		return
	}

	clientID := r.URL.Query().Get("client_id")
	if clientID == "" {
		clientID = app.ID
	}

	q := url.Values{}
	q.Set("redirect_uri", redirectURI)
	q.Set("state", r.URL.Query().Get("state"))
	q.Set("nonce", r.URL.Query().Get("nonce"))
	q.Set("client_id", clientID)

	http.Redirect(w, r, "/login?"+q.Encode(), http.StatusFound)
}

func (h *WebHandler) HandleOIDCToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "无效的表单请求", http.StatusBadRequest)
		return
	}

	clientID, clientSecret, ok := r.BasicAuth()
	if !ok {
		clientID = r.FormValue("client_id")
		clientSecret = r.FormValue("client_secret")
	}

	matchedApp, appFound := findAppByID(clientID)
	if !appFound || matchedApp.ClientSecret == "" || matchedApp.ClientSecret != clientSecret {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
		return
	}

	code := r.FormValue("code")
	authCodesMu.Lock()
	authData, exists := authCodes[code]
	if exists {
		delete(authCodes, code)
	}
	authCodesMu.Unlock()

	if !exists || authData.EmployeeID == "" {
		http.Error(w, `{"error":"invalid_grant","error_description":"invalid or consumed code"}`, http.StatusBadRequest)
		return
	}
	if !authData.ExpiresAt.IsZero() && time.Now().After(authData.ExpiresAt) {
		http.Error(w, `{"error":"invalid_grant","error_description":"code expired"}`, http.StatusBadRequest)
		return
	}
	if authData.ClientID != "" && authData.ClientID != clientID {
		http.Error(w, `{"error":"invalid_grant","error_description":"client_id mismatch"}`, http.StatusBadRequest)
		return
	}

	employeeID := authData.EmployeeID
	user, _ := h.userRepo.GetByEmployeeID(employeeID)

	// 防线 3：Token 交换阶段再次强制核验应用访问权限
	if !canAccessApp(user, matchedApp) {
		log.Printf("[AUTHZ] 拦截越权 Token 交换: 工号=%s 目标应用=%s\n", employeeID, matchedApp.ID)
		http.Error(w, `{"error":"access_denied","error_description":"user is not authorized for this application"}`, http.StatusForbidden)
		return
	}

	name := employeeID
	email := fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain)
	role := "user"
	if user != nil {
		if user.Name != "" {
			name = user.Name
		}
		if user.FakeEmail != "" {
			email = user.FakeEmail
		}
		if user.Role != "" {
			role = user.Role
		}
	}

	privKey := ensureRSAKey()
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":            employeeID,
		"iss":            resolveIssuer(r),
		"aud":            clientID,
		"name":           name,
		"email":          email,
		"email_verified": true,
		"roles":          []string{role},
		"exp":            now.Add(2 * time.Hour).Unix(),
		"iat":            now.Unix(),
	}
	if authData.Nonce != "" {
		claims["nonce"] = authData.Nonce
	}

	tokenObj := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenObj.Header["kid"] = rsaKeyID
	idTokenString, err := tokenObj.SignedString(privKey)
	if err != nil {
		http.Error(w, "签发 Token 失败", http.StatusInternalServerError)
		return
	}

	resp := map[string]any{
		"access_token": idTokenString,
		"id_token":     idTokenString,
		"token_type":   "Bearer",
		"expires_in":   7200,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *WebHandler) HandleOIDCUserInfo(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, "未授权", http.StatusUnauthorized)
		return
	}
	tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

	privKey := ensureRSAKey()
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return &privKey.PublicKey, nil
	})
	if err != nil || token == nil || !token.Valid {
		http.Error(w, "Token 无效", http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		http.Error(w, "Token Claims 异常", http.StatusUnauthorized)
		return
	}
	employeeID, ok := claims["sub"].(string)
	if !ok || employeeID == "" {
		http.Error(w, "缺少 sub", http.StatusUnauthorized)
		return
	}

	user, _ := h.userRepo.GetByEmployeeID(employeeID)
	name := employeeID
	email := fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain)
	role := "user"
	if user != nil {
		if user.Name != "" {
			name = user.Name
		}
		if user.FakeEmail != "" {
			email = user.FakeEmail
		}
		if user.Role != "" {
			role = user.Role
		}
	}

	userInfo := map[string]any{
		"sub":            employeeID,
		"name":           name,
		"email":          email,
		"email_verified": true,
		"roles":          []string{role},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(userInfo)
}

func (h *WebHandler) HandleJWKS(w http.ResponseWriter, r *http.Request) {
	pub := &ensureRSAKey().PublicKey
	nBase64 := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	eBase64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())

	jwks := map[string]any{
		"keys": []map[string]any{
			{
				"kty": "RSA",
				"use": "sig",
				"alg": "RS256",
				"kid": rsaKeyID,
				"n":   nBase64,
				"e":   eBase64,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(jwks)
}
