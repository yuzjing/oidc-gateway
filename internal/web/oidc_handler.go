// ---------------------------------------------------------
// Path: go/aiwebgui/internal/web/oidc_handler.go
// Date: 2026-07-30
// ---------------------------------------------------------
package web

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"oidc-gateway/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthData struct {
	EmployeeID string
	Nonce      string
}

var authCodes = make(map[string]AuthData)

var jwtSecret = []byte("my_secret_oidc_key_2026")

func (h *WebHandler) HandleOIDCDiscovery(w http.ResponseWriter, r *http.Request) {
	issuer := "http://" + r.Host

	config := map[string]interface{}{
		"issuer":                                issuer,
		"authorization_endpoint":                issuer + "/oauth/authorize",
		"token_endpoint":                        issuer + "/oauth/token",
		"userinfo_endpoint":                     issuer + "/oauth/userinfo",
		"jwks_uri":                              issuer + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"HS256"},
		"scopes_supported":                      []string{"openid", "email", "profile", "roles"},
		"claims_supported":                      []string{"sub", "iss", "name", "email", "roles"},
	}

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(config)
}

func (h *WebHandler) HandleOIDCAuthorize(w http.ResponseWriter, r *http.Request) {

	redirectURI := r.URL.Query().Get("redirect_uri")
	state := r.URL.Query().Get("state")
	nonce := r.URL.Query().Get("nonce")

	targetURL := "/login?redirect_uri=" + redirectURI + "&state=" + state + "&nonce=" + nonce
	http.Redirect(w, r, targetURL, http.StatusFound)

}

func (h *WebHandler) HandleOIDCToken(w http.ResponseWriter, r *http.Request) {
	code := r.FormValue("code")

	authData, exists := authCodes[code]
	employeeID := code
	nonce := ""
	if exists {
		employeeID = authData.EmployeeID
		nonce = authData.Nonce
	}

	user, _ := h.userRepo.GetByEmployeeID(employeeID)
	name := employeeID
	email := fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain)
	role := "user"
	if user != nil {
		name = user.Name
		email = user.FakeEmail
		role = user.Role
	}

	// 签发标准 OIDC ID Token (JWT 格式)

	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   employeeID,
		"iss":   "http://" + r.Host,
		"aud":   "openwebui",
		"name":  name,
		"email": email,
		"roles": []string{role},
		"exp":   now.Add(time.Hour * 2).Unix(),
		"iat":   now.Unix(),
	}

	if nonce != "" {
		claims["nonce"] = nonce
	}

	tokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	idTokenString, _ := tokenObj.SignedString(jwtSecret)

	resp := map[string]interface{}{
		"access_token": idTokenString,
		"id_token":     idTokenString,
		"token_type":   "Bearer",
		"expires_in":   3600,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *WebHandler) HandleOIDCUserInfo(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) < 7 {
		http.Error(w, "未授权", http.StatusUnauthorized)
		return
	}

	tokenStr := authHeader[7:]
	token, _ := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		employeeID := claims["sub"].(string)
		user, _ := h.userRepo.GetByEmployeeID(employeeID)

		name := employeeID
		email := fmt.Sprintf("%s@%s", employeeID, config.Global.FakeEmailDomain)
		role := "user"
		if user != nil {
			name = user.Name
			email = user.FakeEmail
			role = user.Role

		}

		userInfo := map[string]interface{}{
			"sub":   employeeID,
			"name":  name,
			"email": email,
			"roles": []string{role},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(userInfo)
		return
	}

	http.Error(w, "Token 无效", http.StatusUnauthorized)

}

// 5. JWKS 密钥端点 (返回符合 JWK RFC 7517 规范的对称密钥，彻底解决 joserfc 报错)
func (h *WebHandler) HandleJWKS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 将我们的共享密钥 openwebui-secret 转为 Base64URL 格式
	secretBase64 := base64.RawURLEncoding.EncodeToString(jwtSecret)

	// 返回符合国际标准的 JWK 密钥集合
	jwks := map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "oct",         // 对称密钥类型 (Octet sequence)
				"k":   secretBase64,  // Base64URL 编码后的密钥内容
				"alg": "HS256",       // 签名算法
				"use": "sig",         // 用于签名 (Signature)
				"kid": "default-key", // 密钥 ID
			},
		},
	}

	_ = json.NewEncoder(w).Encode(jwks)
}
