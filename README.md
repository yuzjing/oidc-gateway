# OIDC Gateway — 企业统一身份认证门户 (IDaaS)

轻量级、无 CGO 依赖（Pure Go）的企业级 **OIDC 1.0 Identity Provider & 统一应用门户**。  
专为内网 AI 基础设施（如 **WeKnora**、**Open WebUI**、**Grafana**、**Dify** 等）设计，提供工号认证、管理员审批流、虚拟邮箱合成、应用导航工作台以及 **Multi-Arch Distroless** 云原生容器化部署方案。

---

## 核心特性

- **标准 OIDC 1.0 Provider (`RS256` + `JWKS`)**
  - 完整实现 Discovery、Authorize、Token、UserInfo 与 `/.well-known/jwks.json` 端点。
  - 首次启动自动生成并持久化 2048 位 RSA 密钥对（`oidc_rsa.pem`），支持动态 `aud` 匹配、POST Form / HTTP Basic Auth 双向客户端校验、`nonce` 防重放与 `redirect_uri` 白名单校验（防开放重定向）。
- **统一应用工作台 (`/portal`)**
  - 支持 **IdP-Initiated**（登录门户后点击应用卡片进入对应系统，支持基于 `required_role` 按角色过滤可见应用）与 **SP-Initiated**（从业务系统发起跳转，已有会话直接 302 静默单点回跳）。
- **工号认证与安全加固**
  - 内置工号注册、IT 管理员审核/密码重置/删除后台、员工自助改密。
  - **虚拟邮箱自动合成**：自动将工号映射为 `<employee_id>@<fake_email_domain>` 写入 `email` claim，无缝适配强依赖邮箱主键的下游系统（如 WeKnora）。
  - **纵深安全**：`bcrypt` 密码哈希存储（兼容平滑升级历史明文记录）、HMAC-SHA256 防篡改会话 Cookie、一次性线程安全随机授权码（60s TTL + 客户端绑定）。
- **12-Factor 配置分离（零代码扩展新应用）**
  - 结构化路由与任意数量的接入应用在 `config.toml`（`[[apps]]`）中声明；敏感密钥通过环境变量 / K8s `Secret`（如 `OIDC_SECRET_<APP_ID>`）动态注入。
- **极致轻量化云原生交付**
  - 基于 `modernc.org/sqlite` 实现 `CGO_ENABLED=0` 静态编译，通过 GitHub Actions 交叉构建 `linux/amd64` + `linux/arm64` 多架构镜像，运行于 **`gcr.io/distroless/static-debian13:nonroot`**（~2MB，UID `65532`，支持只读根文件系统）。

---

## 配置说明

遵循 **配置与密钥分离** 原则，业务拓扑与密钥分别由 `config.toml` 和 `.env`（或 K8s `ConfigMap` + `Secret`）管理。

### 1. 应用与服务配置 (`config.toml`)
```toml
[server]
port = "3090"
host_ip = "192.168.17.220"
public_issuer = "http://192.168.17.220:3090"
company_name = "企业 AI 统一认证平台"
fake_email_domain = "company.com"
enable_wechat = false

[storage]
db_path = "./data/oidc.db"
rsa_key_path = "./data/oidc_rsa.pem"

# 新增接入系统只需追加 [[apps]]
[[apps]]
id = "weknora"
name = "WeKnora 企业知识库"
description = "RAG 智能问答、多模态文档检索与 GraphRAG 知识图谱"
icon = "📚"
entry_url = "http://192.168.17.220:30994/login"
redirect_uris = ["http://192.168.17.220:30994/api/v1/auth/oidc/callback"]

[[apps]]
id = "openwebui"
name = "Open WebUI 对话助手"
description = "通用大模型对话工作台"
icon = "💬"
entry_url = "http://192.168.17.220:3080/oauth/oidc/login"
redirect_uris = ["http://192.168.17.220:3080/oauth/oidc/callback"]
```

### 2. 敏感密钥与环境变量 (`.env`)
复制 `.env.example` 为 `.env`（容器部署时改由 K8s `Secret` 注入）：

```dotenv
CONFIG_PATH=./config.toml

JWT_SECRET=请替换为32位以上随机字符串
ADMIN_PASSWORD=请替换为高强度管理员密码

# 规则约定：自动匹配 config.toml 中对应 id 的应用 (OIDC_SECRET_<大写ID>)
OIDC_SECRET_WEKNORA=weknora-secret-2026
OIDC_SECRET_OPENWEBUI=openwebui-secret-2026

ENABLE_WECHAT=false
WECHAT_CORPID=
WECHAT_AGENTID=
WECHAT_CORPSECRET=
```

---

## 构建与部署

### 方式一：本地开发运行
```bash
go mod tidy
go run ./cmd/server
```

### 方式二：多架构交叉编译（原生静态二进制）
```bash
# ARM64 (如鲲鹏 / 昇腾节点)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o oidc-gateway ./cmd/server

# AMD64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o oidc-gateway ./cmd/server
```

### 方式三：GitHub Actions + Kubernetes / K3s（生产推荐）
1. 推送代码至 `main` 分支或打 `v*` Tag，GitHub Actions（`.github/workflows/release.yml`）自动交叉构建 `linux/amd64,linux/arm64` Distroless 镜像并推送到 `ghcr.io`。
2. 修改 `deploy/oidc-gateway.yaml` 中的镜像地址、密钥以及 `config.toml`（注意 K3s `NodePort` 端口范围 `30000-32767`，如 `:30390`）：
   ```bash
   kubectl apply -f deploy/oidc-gateway.yaml
   ```
   *(Pod 以 `UID 65532` 非特权只读根文件系统运行，持久化数据挂载于 `/data` PVC，并配合 `strategy: Recreate` 避免 SQLite `RWO` 卷锁冲突。)*

---

## 端点一览

### 门户与管理端点
- **统一应用工作台**: `http://<HOST>:<PORT>/portal`
- **统一登录页**: `http://<HOST>:<PORT>/login`
- **退出登录**: `http://<HOST>:<PORT>/logout`
- **员工自助注册**: `http://<HOST>:<PORT>/register`
- **修改密码**: `http://<HOST>:<PORT>/change-password`
- **管理员审核后台**: `http://<HOST>:<PORT>/admin`
- **健康检查探针**: `http://<HOST>:<PORT>/healthz`

### OIDC 1.0 协议端点
- **Discovery**: `http://<HOST>:<PORT>/.well-known/openid-configuration`
- **JWKS (RSA 公钥)**: `http://<HOST>:<PORT>/.well-known/jwks.json`
- **Authorize**: `http://<HOST>:<PORT>/oauth/authorize`
- **Token**: `http://<HOST>:<PORT>/oauth/token`
- **UserInfo**: `http://<HOST>:<PORT>/oauth/userinfo`

---

## 下游系统接入示例（以 WeKnora 为例）

在 WeKnora 后端环境变量（Helm `app.extraEnv`）中添加以下配置，并将网关地址加入 `SSRF_WHITELIST_EXTRA`：

```yaml
- name: OIDC_AUTH_ENABLE
  value: "true"
- name: OIDC_AUTH_PROVIDER_DISPLAY_NAME
  value: "公司统一认证 (工号)"
- name: OIDC_AUTH_ISSUER_URL
  value: "http://192.168.17.220:30390"
- name: OIDC_AUTH_DISCOVERY_URL
  value: "http://192.168.17.220:30390/.well-known/openid-configuration"
- name: OIDC_AUTH_CLIENT_ID
  value: "weknora"
- name: OIDC_AUTH_CLIENT_SECRET
  value: "weknora-secret-2026"
- name: OIDC_AUTH_SCOPES
  value: "openid profile email"
- name: OIDC_USER_INFO_MAPPING_USER_NAME
  value: "name"
- name: OIDC_USER_INFO_MAPPING_EMAIL
  value: "email"
```