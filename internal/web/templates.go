package web

// 1. 登录页面 HTML
const LoginHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.CompanyName}} - 统一身份认证</title>
    <style>
        :root {
            --primary: #2563eb;
            --primary-hover: #1d4ed8;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --border: #e2e8f0;
            --error-bg: #fef2f2;
            --error-text: #ef4444;
            --shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background-color: var(--bg-color);
            background-image: radial-gradient(#e2e8f0 1px, transparent 1px);
            background-size: 24px 24px;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            color: var(--text-main);
        }
        .auth-card {
            background: var(--card-bg);
            width: 100%;
            max-width: 400px;
            padding: 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
            border: 1px solid rgba(255,255,255,0.5);
        }
        .brand-header { text-align: center; margin-bottom: 32px; }
        h2 { font-size: 24px; font-weight: 700; color: var(--text-main); margin-bottom: 8px; letter-spacing: -0.5px; }
        .subtitle { font-size: 14px; color: var(--text-sub); }
        
        .form-group { margin-bottom: 20px; }
        label { display: block; font-size: 13px; font-weight: 600; color: var(--text-main); margin-bottom: 8px; }
        input {
            width: 100%;
            padding: 12px 16px;
            border: 1px solid var(--border);
            border-radius: 8px;
            font-size: 14px;
            transition: all 0.2s ease;
            background: #fff;
        }
        input:focus {
            border-color: var(--primary);
            outline: none;
            box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
        }
        
        .btn-primary {
            width: 100%;
            background: var(--primary);
            color: white;
            border: none;
            padding: 12px;
            border-radius: 8px;
            font-size: 15px;
            font-weight: 600;
            cursor: pointer;
            transition: background 0.2s;
        }
        .btn-primary:hover { background: var(--primary-hover); }
        
        .divider {
            height: 1px;
            background: var(--border);
            margin: 24px 0;
        }
        
        .action-links {
            display: flex;
            justify-content: space-between;
            align-items: center;
            font-size: 13px;
        }
        .link {
            color: var(--text-sub);
            text-decoration: none;
            transition: color 0.2s;
        }
        .link:hover { color: var(--primary); }
        .link-bold { font-weight: 600; color: var(--primary); }

        .msg-box {
            padding: 12px 16px;
            border-radius: 8px;
            font-size: 13px;
            margin-bottom: 24px;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .msg-error { background: var(--error-bg); color: var(--error-text); border: 1px solid #fecaca; }
    </style>
</head>
<body>
    <div class="auth-card">
        <div class="brand-header">
            <h2>{{.CompanyName}}</h2>
            <p class="subtitle">企业统一身份认证平台</p>
        </div>

        {{if .ErrorMsg}}
            <div class="msg-box msg-error">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
                {{.ErrorMsg}}
            </div>
        {{end}}

        <form action="/login" method="POST">
            <input type="hidden" name="redirect_uri" value="{{.RedirectURI}}">
            <input type="hidden" name="state" value="{{.State}}">
            <input type="hidden" name="nonce" value="{{.Nonce}}">
            <input type="hidden" name="client_id" value="{{.ClientID}}">
            
            <div class="form-group">
                <label for="employee_id">工号 / Employee ID</label>
                <input type="text" id="employee_id" name="employee_id" placeholder="请输入您的工号" required autofocus autocomplete="username">
            </div>
            
            <div class="form-group">
                <label for="password">密码 / Password</label>
                <input type="password" id="password" name="password" placeholder="请输入登录密码" required autocomplete="current-password">
            </div>
            
            <button type="submit" class="btn-primary">安全登录</button>
        </form>

        <div class="divider"></div>

        <div class="action-links">
            <a href="/forgot-password" class="link">忘记密码?</a>
            <span style="color:#e2e8f0">|</span>
            <a href="/change-password" class="link">修改密码</a>
            <div>
                <span style="color:var(--text-sub)">新员工?</span>
                <a href="/register" class="link link-bold" style="margin-left: 4px;">注册账号</a>
            </div>
        </div>
    </div>
</body>
</html>
`

// 2. 注册页面 HTML
const RegisterHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>员工自助注册</title>
    <style>
        :root {
            --primary: #2563eb;
            --primary-hover: #1d4ed8;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --border: #e2e8f0;
            --error-bg: #fef2f2;
            --error-text: #ef4444;
            --shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background-color: var(--bg-color);
            background-image: radial-gradient(#e2e8f0 1px, transparent 1px);
            background-size: 24px 24px;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            color: var(--text-main);
            padding: 20px;
        }
        .auth-card {
            background: var(--card-bg);
            width: 100%;
            max-width: 420px;
            padding: 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
        }
        h2 { font-size: 22px; font-weight: 700; color: var(--text-main); margin-bottom: 8px; text-align: center; }
        .subtitle { font-size: 14px; color: var(--text-sub); text-align: center; margin-bottom: 32px; }
        
        .form-group { margin-bottom: 16px; }
        label { display: block; font-size: 13px; font-weight: 600; color: var(--text-main); margin-bottom: 6px; }
        input {
            width: 100%;
            padding: 10px 14px;
            border: 1px solid var(--border);
            border-radius: 8px;
            font-size: 14px;
            transition: all 0.2s ease;
        }
        input:focus {
            border-color: var(--primary);
            outline: none;
            box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
        }
        
        .btn-submit {
            width: 100%;
            background: var(--primary);
            color: white;
            border: none;
            padding: 12px;
            border-radius: 8px;
            font-size: 15px;
            font-weight: 600;
            cursor: pointer;
            margin-top: 24px;
            transition: background 0.2s;
        }
        .btn-submit:hover { background: var(--primary-hover); }
        
        .msg-box {
            padding: 12px 16px;
            border-radius: 8px;
            font-size: 13px;
            margin-bottom: 24px;
            background: var(--error-bg);
            color: var(--error-text);
            border: 1px solid #fecaca;
        }

        .footer-link {
            display: block;
            text-align: center;
            margin-top: 24px;
            font-size: 13px;
            color: var(--text-sub);
        }
        .footer-link a { color: var(--primary); text-decoration: none; font-weight: 600; }
        .footer-link a:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <div class="auth-card">
        <h2>员工自助注册</h2>
        <p class="subtitle">请填写真实信息以提交审核</p>

        {{if .ErrorMsg}}
            <div class="msg-box">{{.ErrorMsg}}</div>
        {{end}}

        <form action="/register" method="POST">
            <div class="form-group">
                <label>工号</label>
                <input type="text" name="employee_id" placeholder="请填入工号" required>
            </div>
            <div class="form-group">
                <label>真实姓名</label>
                <input type="text" name="name" placeholder="请填入真实姓名" required>
            </div>
            <div class="form-group">
                <label>所属部门</label>
                <input type="text" name="department" placeholder="请填入所属部门" required>
            </div>
            <div class="form-group">
                <label>设置密码</label>
                <input type="password" name="password" placeholder="建议包含字母和数字" required>
            </div>
            
            <button type="submit" class="btn-submit">提交审核申请</button>
        </form>

        <div class="footer-link">
            已有账号？<a href="/login">返回登录</a>
        </div>
    </div>
</body>
</html>
`

// 3. 审核状态提示页面 HTML
const StatusHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>账号状态</title>
    <style>
        :root {
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background-color: var(--bg-color);
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
        }
        .status-card {
            background: var(--card-bg);
            padding: 48px 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
            text-align: center;
            max-width: 400px;
            width: 90%;
        }
        .icon-wrapper {
            width: 64px;
            height: 64px;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            margin: 0 auto 24px;
            font-size: 32px;
        }
        .pending .icon-wrapper { background: #fffbeb; color: #d97706; }
        .approved .icon-wrapper { background: #f0fdf4; color: #16a34a; }
        
        h2 { font-size: 20px; color: var(--text-main); margin-bottom: 12px; }
        .user-info {
            background: #f1f5f9;
            padding: 12px;
            border-radius: 8px;
            font-size: 13px;
            color: var(--text-sub);
            margin-bottom: 24px;
            display: inline-block;
            width: 100%;
        }
        .user-info strong { color: var(--text-main); }
        
        .desc { font-size: 14px; color: var(--text-sub); line-height: 1.6; margin-bottom: 32px; }
        
        .btn-back {
            display: inline-block;
            background: var(--text-main);
            color: white;
            padding: 10px 24px;
            border-radius: 8px;
            text-decoration: none;
            font-size: 14px;
            font-weight: 500;
            transition: opacity 0.2s;
        }
        .btn-back:hover { opacity: 0.9; }
    </style>
</head>
<body>
    <div class="status-card {{if eq .Status "pending"}}pending{{else if eq .Status "approved"}}approved{{else}}pending{{end}}">
        {{if eq .Status "approved"}}
            <div class="icon-wrapper">✅</div>
            <h2>审核已通过</h2>
            <div class="user-info">
                <strong>{{.EmployeeID}}</strong> | {{.Name}} ({{.Department}})
            </div>
            <p class="desc">恭喜！您已获得访问权限。<br>现在可以使用您的工号和密码登录系统。</p>
        {{else}}
            <div class="icon-wrapper">⏳</div>
            <h2>等待管理员审核</h2>
            <div class="user-info">
                <strong>{{.EmployeeID}}</strong> | {{.Name}} ({{.Department}})
            </div>
            <p class="desc">您的注册申请已提交至系统。<br>请联系部门管理员或 IT 支持进行审批并开通应用权限。</p>
        {{end}}

        <a href="/login" class="btn-back">返回登录页</a>
    </div>
</body>
</html>
`

// 4. 管理员登录验证页 HTML
const AdminLoginHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>管理员后台 - 统一身份认证</title>
    <style>
        :root {
            --primary: #2563eb;
            --primary-hover: #1d4ed8;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --border: #e2e8f0;
            --error-bg: #fef2f2;
            --error-text: #ef4444;
            --shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background-color: var(--bg-color);
            background-image: radial-gradient(#e2e8f0 1px, transparent 1px);
            background-size: 24px 24px;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            color: var(--text-main);
        }
        .auth-card {
            background: var(--card-bg);
            width: 100%;
            max-width: 400px;
            padding: 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
            border: 1px solid rgba(255,255,255,0.5);
        }
        .brand-header { text-align: center; margin-bottom: 32px; }
        h2 { font-size: 24px; font-weight: 700; color: var(--text-main); margin-bottom: 8px; letter-spacing: -0.5px; }
        .subtitle { font-size: 14px; color: var(--text-sub); }
        
        .form-group { margin-bottom: 20px; }
        label { display: block; font-size: 13px; font-weight: 600; color: var(--text-main); margin-bottom: 8px; }
        input {
            width: 100%;
            padding: 12px 16px;
            border: 1px solid var(--border);
            border-radius: 8px;
            font-size: 14px;
            transition: all 0.2s ease;
            background: #fff;
        }
        input:focus {
            border-color: var(--primary);
            outline: none;
            box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1);
        }
        
        .btn-primary {
            width: 100%;
            background: var(--primary);
            color: white;
            border: none;
            padding: 12px;
            border-radius: 8px;
            font-size: 15px;
            font-weight: 600;
            cursor: pointer;
            transition: background 0.2s;
        }
        .btn-primary:hover { background: var(--primary-hover); }

        .msg-box {
            padding: 12px 16px;
            border-radius: 8px;
            font-size: 13px;
            margin-bottom: 24px;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        .msg-error { background: var(--error-bg); color: var(--error-text); border: 1px solid #fecaca; }
        
        .admin-badge {
            display: inline-block;
            background: #0f172a;
            color: white;
            font-size: 10px;
            padding: 2px 6px;
            border-radius: 4px;
            vertical-align: middle;
            margin-left: 8px;
            font-weight: normal;
        }
    </style>
</head>
<body>
    <div class="auth-card">
        <div class="brand-header">
            <h2>管理员控制台 <span class="admin-badge">ADMIN</span></h2>
            <p class="subtitle">请输入安全密钥以访问后台</p>
        </div>

        {{if .ErrorMsg}}
            <div class="msg-box msg-error">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
                {{.ErrorMsg}}
            </div>
        {{end}}

        <form action="/admin/login" method="POST">
            <div class="form-group">
                <label for="password">安全密钥 / Security Key</label>
                <input type="password" id="password" name="password" placeholder="请输入管理员密码" required autofocus>
            </div>
            
            <button type="submit" class="btn-primary">进入后台</button>
        </form>
    </div>
</body>
</html>
`

// 5. 管理员全用户管理后台 HTML（含应用授权弹窗）
const AdminHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>用户管理中心</title>
    <style>
        :root {
            --primary: #2563eb;
            --danger: #ef4444;
            --success: #10b981;
            --warning: #f59e0b;
            --bg: #f8fafc;
            --surface: #ffffff;
            --text: #0f172a;
            --text-light: #64748b;
            --border: #e2e8f0;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: var(--bg);
            color: var(--text);
            margin: 0;
            padding: 40px;
        }
        .container {
            max-width: 1120px;
            margin: 0 auto;
            background: var(--surface);
            border-radius: 12px;
            box-shadow: 0 1px 3px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .header {
            padding: 24px 32px;
            border-bottom: 1px solid var(--border);
            display: flex;
            justify-content: space-between;
            align-items: center;
            background: #fff;
        }
        .header h2 { margin: 0; font-size: 18px; font-weight: 600; }
        .btn-logout {
            color: var(--text-light);
            text-decoration: none;
            font-size: 13px;
            border: 1px solid var(--border);
            padding: 6px 12px;
            border-radius: 6px;
            transition: all 0.2s;
        }
        .btn-logout:hover { border-color: var(--danger); color: var(--danger); background: #fef2f2; }
        
        table { width: 100%; border-collapse: collapse; }
        th {
            text-align: left;
            padding: 14px 20px;
            background: #f8fafc;
            color: var(--text-light);
            font-size: 12px;
            text-transform: uppercase;
            letter-spacing: 0.5px;
            font-weight: 600;
            border-bottom: 1px solid var(--border);
        }
        td {
            padding: 14px 20px;
            border-bottom: 1px solid var(--border);
            font-size: 14px;
            vertical-align: middle;
        }
        tr:last-child td { border-bottom: none; }
        tr:hover { background: #f8fafc; }
        
        .badge {
            display: inline-flex;
            align-items: center;
            padding: 4px 10px;
            border-radius: 99px;
            font-size: 12px;
            font-weight: 600;
        }
        .badge-pending { background: #fffbeb; color: #b45309; }
        .badge-approved { background: #ecfdf5; color: #047857; }
        .badge-app { background: #eff6ff; color: #1d4ed8; font-family: monospace; font-size: 12px; padding: 3px 8px; border-radius: 6px; }
        .badge-empty { background: #f1f5f9; color: #64748b; font-size: 12px; padding: 3px 8px; border-radius: 6px; }
        
        .actions { display: flex; gap: 6px; flex-wrap: wrap; justify-content: flex-end; }
        .btn-sm {
            border: none;
            padding: 6px 10px;
            border-radius: 6px;
            font-size: 12px;
            font-weight: 500;
            cursor: pointer;
            transition: opacity 0.2s;
        }
        .btn-approve { background: var(--primary); color: white; }
        .btn-apps { background: #eff6ff; color: #1d4ed8; border: 1px solid #bfdbfe; }
        .btn-delete { background: white; border: 1px solid var(--border); color: var(--text-light); }
        .btn-delete:hover { background: #fef2f2; border-color: #fecaca; color: var(--danger); }
        
        .empty-state {
            text-align: center;
            padding: 60px;
            color: var(--text-light);
        }
        .footer-nav {
            padding: 20px 32px;
            border-top: 1px solid var(--border);
            background: #f8fafc;
        }
        .footer-nav a { color: var(--primary); text-decoration: none; font-size: 13px; font-weight: 500; }

        .modal-backdrop {
            display: none;
            position: fixed;
            top: 0; left: 0; width: 100%; height: 100%;
            background: rgba(0,0,0,0.5);
            z-index: 1000;
        }
        .modal-box {
            background: white;
            padding: 24px;
            border-radius: 12px;
            max-width: 420px;
            margin: 100px auto;
        }
        .app-check-item {
            display: flex;
            align-items: center;
            gap: 10px;
            padding: 10px 12px;
            border: 1px solid var(--border);
            border-radius: 8px;
            margin-bottom: 8px;
            cursor: pointer;
            font-size: 14px;
        }
        .app-check-item:hover { background: #f8fafc; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h2>用户权限管理中心</h2>
            <a href="/admin/logout" class="btn-logout">退出管理</a>
        </div>
        {{if .ResetSuccess}}
        <div style="background:#f0fdf4; border:1px solid #bbf7d0; color:#166534; padding:12px 16px; border-radius:8px; margin:16px 32px 0; font-size:14px;">
            ✅ {{.ResetSuccess}}
        </div>
        {{end}}

        {{if .ResetError}}
        <div style="background:#fef2f2; border:1px solid #fecaca; color:#991b1b; padding:12px 16px; border-radius:8px; margin:16px 32px 0; font-size:14px;">
            ❌ {{.ResetError}}
        </div>
        {{end}}    
        <table>
            <thead>
                <tr>
                    <th>工号</th>
                    <th>姓名</th>
                    <th>部门</th>
                    <th>虚拟邮箱</th>
                    <th>已授权系统</th>
                    <th>状态</th>
                    <th style="text-align: right;">操作</th>
                </tr>
            </thead>
            <tbody>
                {{range .Users}}
                <tr>
                    <td style="font-family: monospace; font-weight: 500;">{{.EmployeeID}}</td>
                    <td style="font-weight: 500;">{{.Name}}</td>
                    <td>{{.Department}}</td>
                    <td style="color: var(--text-light); font-size: 13px;">{{.FakeEmail}}</td>
                    <td>
                        {{if .AllowedApps}}
                            <span class="badge-app">{{.AllowedApps}}</span>
                        {{else}}
                            <span class="badge-empty">未授权</span>
                        {{end}}
                    </td>
                    <td>
                        {{if eq .Status "pending"}}
                            <span class="badge badge-pending">待审核</span>
                        {{else}}
                            <span class="badge badge-approved">正常</span>
                        {{end}}
                    </td>
                    <td style="text-align: right;">
                        <div class="actions">
                            {{if eq .Status "pending"}}
                                <form action="/admin/approve" method="POST" style="margin:0;">
                                    <input type="hidden" name="employee_id" value="{{.EmployeeID}}" />
                                    <button type="submit" class="btn-sm btn-approve">通过</button>
                                </form>
                            {{end}}
                            <button type="button" class="btn-sm btn-apps"
                                data-id="{{.EmployeeID}}"
                                data-name="{{.Name}}"
                                data-apps="{{.AllowedApps}}"
                                onclick="openAppsModal(this)">
                                授权应用
                            </button>
                            <button type="button" class="btn-sm btn-delete" 
                                data-id="{{.EmployeeID}}"
                                data-name="{{.Name}}"
                                onclick="openResetModal(this)"
                                style="color: var(--warning); border-color: #fcd34d; background: #fffbeb;">
                                重置密码
                            </button>
                            <form action="/admin/delete" method="POST" style="margin:0;" onsubmit="return confirm('警告：确定要永久删除该用户吗？此操作不可恢复。');">
                                <input type="hidden" name="employee_id" value="{{.EmployeeID}}" />
                                <button type="submit" class="btn-sm btn-delete">删除</button>
                            </form>
                        </div>
                    </td>
                </tr>
                {{else}}
                <tr>
                    <td colspan="7" class="empty-state">暂无用户数据</td>
                </tr>
                {{end}}
            </tbody>
        </table>
        
        <div class="footer-nav">
            <a href="/portal">← 返回应用工作台</a>
        </div>
    </div>

    <!-- 重置密码弹窗 -->
    <div id="resetModal" class="modal-backdrop">
        <div class="modal-box">
            <h3 style="margin:0 0 8px;">重置密码</h3>
            <p id="resetUserName" style="margin:0 0 16px; color:#64748b; font-size:14px;"></p>
            
            <form id="resetForm" action="/admin/reset-password" method="POST">
                <input type="hidden" name="employee_id" id="resetEmployeeID">
                <label style="display:block; margin-bottom:4px; font-size:13px; font-weight:500;">新密码 *</label>
                <input type="password" name="new_password" required placeholder="请输入新密码" 
                        style="width:100%; padding:8px 12px; border:1px solid #e2e8f0; border-radius:6px; box-sizing:border-box; margin-bottom:16px;">
                
                <div style="display:flex; gap:8px; justify-content:flex-end;">
                    <button type="button" onclick="closeModal('resetModal')" 
                            style="padding:8px 16px; border:1px solid #e2e8f0; border-radius:6px; background:white; cursor:pointer;">取消</button>
                    <button type="submit" 
                            style="padding:8px 16px; border:none; border-radius:6px; background:#2563eb; color:white; cursor:pointer;">确认重置</button>
                </div>
            </form>
        </div>
    </div>

    <!-- 应用授权弹窗（动态读取 config.toml 中的 [[apps]]） -->
    <div id="appsModal" class="modal-backdrop">
        <div class="modal-box">
            <h3 style="margin:0 0 8px;">授权可访问系统</h3>
            <p id="appsUserName" style="margin:0 0 16px; color:#64748b; font-size:14px;"></p>

            <form action="/admin/update-apps" method="POST">
                <input type="hidden" name="employee_id" id="appsEmployeeID">
                <div style="margin-bottom:16px;">
                    {{range .Apps}}
                    <label class="app-check-item">
                        <input type="checkbox" name="apps" value="{{.ID}}" class="app-checkbox">
                        <span>{{.Icon}} <strong>{{.Name}}</strong> <span style="color:#64748b; font-size:12px;">({{.ID}})</span></span>
                    </label>
                    {{end}}
                    <label class="app-check-item" style="border-style:dashed;">
                        <input type="checkbox" name="apps" value="*" class="app-checkbox">
                        <span>🌟 <strong>全部系统 (*)</strong> <span style="color:#64748b; font-size:12px;">放行所有未来新增应用</span></span>
                    </label>
                </div>

                <div style="display:flex; gap:8px; justify-content:flex-end;">
                    <button type="button" onclick="closeModal('appsModal')" 
                            style="padding:8px 16px; border:1px solid #e2e8f0; border-radius:6px; background:white; cursor:pointer;">取消</button>
                    <button type="submit" 
                            style="padding:8px 16px; border:none; border-radius:6px; background:#2563eb; color:white; cursor:pointer;">保存权限</button>
                </div>
            </form>
        </div>
    </div>

    <script>
    function openResetModal(btn) {
        document.getElementById('resetEmployeeID').value = btn.dataset.id;
        document.getElementById('resetUserName').textContent = '用户：' + btn.dataset.name + ' (' + btn.dataset.id + ')';
        document.getElementById('resetModal').style.display = 'block';
    }

    function openAppsModal(btn) {
        document.getElementById('appsEmployeeID').value = btn.dataset.id;
        document.getElementById('appsUserName').textContent = '为 [' + btn.dataset.name + ' (' + btn.dataset.id + ')] 勾选允许访问的系统：';
        var current = (btn.dataset.apps || '').split(',').map(function(s){ return s.trim(); }).filter(Boolean);
        var boxes = document.querySelectorAll('#appsModal .app-checkbox');
        boxes.forEach(function(cb) {
            cb.checked = current.indexOf(cb.value) !== -1;
        });
        document.getElementById('appsModal').style.display = 'block';
    }

    function closeModal(id) {
        document.getElementById(id).style.display = 'none';
    }

    ['resetModal', 'appsModal'].forEach(function(id) {
        document.getElementById(id).addEventListener('click', function(e) {
            if (e.target === this) closeModal(id);
        });
    });
    </script>
</body>
</html>
`

// 6. 修改密码页面 HTML
const ChangePasswordHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>修改密码</title>
    <style>
        :root {
            --primary: #2563eb;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --border: #e2e8f0;
            --error-bg: #fef2f2;
            --error-text: #ef4444;
            --success-bg: #f0fdf4;
            --success-text: #16a34a;
            --shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background-color: var(--bg-color);
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            color: var(--text-main);
        }
        .auth-card {
            background: var(--card-bg);
            width: 100%;
            max-width: 400px;
            padding: 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
        }
        h2 { font-size: 22px; font-weight: 700; color: var(--text-main); margin-bottom: 24px; text-align: center; }
        
        .form-group { margin-bottom: 16px; }
        label { display: block; font-size: 13px; font-weight: 600; color: var(--text-main); margin-bottom: 6px; }
        input {
            width: 100%;
            padding: 10px 14px;
            border: 1px solid var(--border);
            border-radius: 8px;
            font-size: 14px;
            transition: all 0.2s ease;
        }
        input:focus { border-color: var(--primary); outline: none; box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.1); }
        
        .btn-primary {
            width: 100%;
            background: var(--primary);
            color: white;
            border: none;
            padding: 12px;
            border-radius: 8px;
            font-size: 15px;
            font-weight: 600;
            cursor: pointer;
            margin-top: 16px;
        }
        .btn-primary:hover { background: #1d4ed8; }
        
        .msg-box {
            padding: 12px 16px;
            border-radius: 8px;
            font-size: 13px;
            margin-bottom: 24px;
        }
        .msg-error { background: var(--error-bg); color: var(--error-text); border: 1px solid #fecaca; }
        .msg-success { background: var(--success-bg); color: var(--success-text); border: 1px solid #bbf7d0; }
        
        .back-link {
            display: block;
            text-align: center;
            margin-top: 24px;
            font-size: 13px;
            color: var(--primary);
            text-decoration: none;
        }
        .back-link:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <div class="auth-card">
        <h2>修改登录密码</h2>

        {{if .ErrorMsg}}
            <div class="msg-box msg-error">{{.ErrorMsg}}</div>
        {{end}}
        {{if .SuccessMsg}}
            <div class="msg-box msg-success">{{.SuccessMsg}}</div>
        {{end}}

        <form action="/change-password" method="POST">
            <div class="form-group">
                <label>工号</label>
                <input type="text" name="employee_id" placeholder="请输入工号" required>
            </div>
            <div class="form-group">
                <label>原密码</label>
                <input type="password" name="old_password" placeholder="验证身份" required>
            </div>
            <div class="form-group">
                <label>新密码</label>
                <input type="password" name="new_password" placeholder="设置新密码" required>
            </div>
            <button type="submit" class="btn-primary">确认修改</button>
        </form>
        <a href="/portal" class="back-link">返回工作台 / 登录页</a>
    </div>
</body>
</html>
`

// 7. 忘记密码提示页 HTML
const ForgotPasswordHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>找回密码</title>
    <style>
        :root {
            --primary: #2563eb;
            --bg-color: #f8fafc;
            --card-bg: #ffffff;
            --text-main: #0f172a;
            --text-sub: #64748b;
            --shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background-color: var(--bg-color);
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            color: var(--text-main);
        }
        .auth-card {
            background: var(--card-bg);
            width: 100%;
            max-width: 400px;
            padding: 40px;
            border-radius: 16px;
            box-shadow: var(--shadow);
            text-align: center;
        }
        h2 { font-size: 22px; font-weight: 700; margin-bottom: 16px; }
        .desc { font-size: 14px; color: var(--text-sub); line-height: 1.6; margin-bottom: 32px; }
        .btn-back {
            display: inline-block;
            background: var(--primary);
            color: white;
            padding: 10px 24px;
            border-radius: 8px;
            text-decoration: none;
            font-size: 14px;
            font-weight: 500;
        }
    </style>
</head>
<body>
    <div class="auth-card">
        <h2>无法自动重置密码</h2>
        <p class="desc">
            为了保障账号安全，系统暂不支持在线自助重置密码。<br><br>
            请联系 IT 支持中心，<br>
            提供您的<strong>工号</strong>和<strong>姓名</strong>进行人工核验重置。
        </p>
        <a href="/login" class="btn-back">返回登录页</a>
    </div>
</body>
</html>
`

// 8. 过渡跳转页面 HTML（保留以兼容 wechat_handler.go）
const AlreadyLoggedInHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>登录跳转中</title>
    <meta http-equiv="refresh" content="2;url={{.TargetURL}}">
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: #f8fafc;
            display: flex;
            justify-content: center;
            align-items: center;
            height: 100vh;
            margin: 0;
            color: #0f172a;
        }
        .card {
            background: white;
            padding: 40px;
            border-radius: 16px;
            box-shadow: 0 10px 25px -5px rgba(0,0,0,0.05);
            text-align: center;
            max-width: 360px;
            width: 100%;
        }
        .avatar { font-size: 48px; margin-bottom: 16px; }
        h2 { margin: 0 0 8px 0; font-size: 20px; font-weight: 600; }
        p { color: #64748b; font-size: 14px; margin: 0 0 24px 0; line-height: 1.5; }
        .btn {
            display: block;
            background: #2563eb;
            color: white;
            padding: 12px 20px;
            border-radius: 8px;
            text-decoration: none;
            font-size: 14px;
            font-weight: 500;
            transition: background 0.2s;
        }
        .btn:hover { background: #1d4ed8; }
    </style>
</head>
<body>
    <div class="card">
        <div class="avatar">👋</div>
        <h2>欢迎回来，{{.Name}}！</h2>
        <p>检测到您已成功登录系统<br>正在为您跳转至应用平台...</p>
        <a href="{{.TargetURL}}" class="btn">立即跳转</a>
    </div>
</body>
</html>
`

// 9. 企业统一认证应用工作台 Portal HTML
const PortalHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.CompanyName}} - 应用工作台</title>
    <style>
        :root {
            --primary: #2563eb;
            --primary-light: #eff6ff;
            --bg: #f8fafc;
            --surface: #ffffff;
            --text: #0f172a;
            --text-sub: #64748b;
            --border: #e2e8f0;
        }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: var(--bg);
            color: var(--text);
            min-height: 100vh;
        }
        .topbar {
            background: var(--surface);
            border-bottom: 1px solid var(--border);
            padding: 16px 32px;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .brand { font-size: 18px; font-weight: 700; }
        .user-bar { display: flex; align-items: center; gap: 12px; font-size: 13px; }
        .user-pill {
            background: var(--primary-light);
            color: var(--primary);
            padding: 6px 12px;
            border-radius: 99px;
            font-weight: 600;
        }
        .nav-btn {
            text-decoration: none;
            color: var(--text-sub);
            border: 1px solid var(--border);
            padding: 6px 12px;
            border-radius: 6px;
            transition: all 0.2s;
        }
        .nav-btn:hover { border-color: var(--primary); color: var(--primary); }
        .nav-btn.danger:hover { border-color: #ef4444; color: #ef4444; }
        .container { max-width: 1024px; margin: 48px auto; padding: 0 24px; }
        .section-title { font-size: 22px; font-weight: 700; margin-bottom: 8px; }
        .section-sub { color: var(--text-sub); font-size: 14px; margin-bottom: 32px; }
        .grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
            gap: 20px;
        }
        .app-card {
            background: var(--surface);
            border: 1px solid var(--border);
            border-radius: 14px;
            padding: 24px;
            text-decoration: none;
            color: inherit;
            display: flex;
            flex-direction: column;
            transition: all 0.2s ease;
            box-shadow: 0 1px 2px rgba(0,0,0,0.04);
        }
        .app-card:hover {
            transform: translateY(-2px);
            border-color: var(--primary);
            box-shadow: 0 10px 20px -5px rgba(37, 99, 235, 0.12);
        }
        .app-icon { font-size: 32px; margin-bottom: 14px; }
        .app-name { font-size: 17px; font-weight: 700; margin-bottom: 8px; }
        .app-desc { font-size: 13px; color: var(--text-sub); line-height: 1.6; flex: 1; }
        .app-enter {
            margin-top: 18px;
            font-size: 13px;
            font-weight: 600;
            color: var(--primary);
        }
        .empty-portal {
            background: var(--surface);
            border: 1px dashed var(--border);
            border-radius: 14px;
            padding: 48px 24px;
            text-align: center;
            color: var(--text-sub);
            font-size: 14px;
        }
    </style>
</head>
<body>
    <header class="topbar">
        <div class="brand">{{.CompanyName}}</div>
        <div class="user-bar">
            <span class="user-pill">{{.User.Name}} ({{.User.EmployeeID}} · {{.User.Department}})</span>
            {{if .IsAdmin}}
                <a href="/admin" class="nav-btn">管理后台</a>
            {{end}}
            <a href="/change-password" class="nav-btn">修改密码</a>
            <a href="/logout" class="nav-btn danger">退出登录</a>
        </div>
    </header>

    <main class="container">
        <h1 class="section-title">请选择要进入的系统</h1>
        <p class="section-sub">您已完成统一身份认证，点击下方已授权的应用卡片即可进入（关联邮箱：{{.User.FakeEmail}}）</p>

        {{if .Apps}}
        <div class="grid">
            {{range .Apps}}
            <a href="{{.EntryURL}}" class="app-card">
                <div class="app-icon">{{.Icon}}</div>
                <div class="app-name">{{.Name}}</div>
                <div class="app-desc">{{.Description}}</div>
                <div class="app-enter">进入系统 →</div>
            </a>
            {{end}}
        </div>
        {{else}}
        <div class="empty-portal">
            当前账号暂未开通任何业务系统访问权限，请联系 IT 管理员在后台为您授权应用。
        </div>
        {{end}}
    </main>
</body>
</html>
`

// 10. 403 无权访问拦截页面 HTML
const ForbiddenHTML = `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>无权访问 - {{.CompanyName}}</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: #f8fafc;
            display: flex;
            justify-content: center;
            align-items: center;
            min-height: 100vh;
            margin: 0;
            color: #0f172a;
        }
        .card {
            background: white;
            padding: 40px;
            border-radius: 16px;
            box-shadow: 0 10px 25px -5px rgba(0,0,0,0.08);
            text-align: center;
            max-width: 420px;
            width: 92%;
        }
        .icon { font-size: 48px; margin-bottom: 16px; }
        h2 { margin: 0 0 12px; font-size: 20px; color: #dc2626; }
        p { color: #64748b; font-size: 14px; line-height: 1.6; margin: 0 0 28px; }
        .actions { display: flex; gap: 12px; justify-content: center; }
        .btn-primary {
            background: #2563eb;
            color: white;
            padding: 10px 20px;
            border-radius: 8px;
            text-decoration: none;
            font-size: 14px;
            font-weight: 500;
        }
        .btn-secondary {
            background: white;
            color: #64748b;
            border: 1px solid #e2e8f0;
            padding: 10px 20px;
            border-radius: 8px;
            text-decoration: none;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="card">
        <div class="icon">🚫</div>
        <h2>暂无该系统访问权限</h2>
        <p>
            员工 <strong>{{.User.Name}} ({{.User.EmployeeID}})</strong>，您已通过统一认证，<br>
            但尚未获得 <strong>{{.AppName}} ({{.AppID}})</strong> 的访问授权。<br><br>
            如需使用，请联系 IT 管理员在后台为您开通权限。
        </p>
        <div class="actions">
            <a href="/portal" class="btn-primary">返回我的工作台</a>
            <a href="/logout" class="btn-secondary">切换账号</a>
        </div>
    </div>
</body>
</html>
`
