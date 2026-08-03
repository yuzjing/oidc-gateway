// internal/web/templates.go
package web

// 1. 美化版登录页面 HTML
const LoginHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>{{.CompanyName}}</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .card { background: white; padding: 35px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); width: 340px; }
        h2 { text-align: center; color: #1a1a1a; margin-top: 0; margin-bottom: 25px; font-size: 20px; }
        .form-group { margin-bottom: 16px; }
        label { display: block; margin-bottom: 6px; font-size: 13px; color: #666; font-weight: 500; }
        input { width: 100%; padding: 10px 12px; border: 1px solid #d9d9d9; border-radius: 6px; font-size: 14px; box-sizing: border-box; transition: all 0.2s; }
        input:focus { border-color: #1677ff; outline: none; box-shadow: 0 0 0 2px rgba(5,145,255,0.1); }
        .btn-primary { width: 100%; background: #1677ff; color: white; border: none; padding: 11px; border-radius: 6px; font-size: 15px; font-weight: 500; cursor: pointer; margin-top: 8px; }
        .btn-primary:hover { background: #4096ff; }
        .register-box { text-align: center; margin-top: 25px; padding-top: 20px; border-top: 1px solid #f0f0f0; font-size: 13px; color: #8c8c8c; }
        .btn-secondary { display: inline-block; margin-top: 10px; color: #595959; border: 1px solid #d9d9d9; padding: 7px 16px; border-radius: 6px; text-decoration: none; font-size: 13px; transition: all 0.2s; }
        .btn-secondary:hover { border-color: #1677ff; color: #1677ff; background: #f0f5ff; }
        .error-msg { background: #fff2f0; border: 1px solid #ffccc7; color: #ff4d4f; padding: 10px 12px; border-radius: 6px; font-size: 13px; margin-bottom: 18px; }
    </style>
</head>
<body>
    <div class="card">
        <h2>{{.CompanyName}}</h2>

        {{if .ErrorMsg}}
            <div class="error-msg">⚠️ {{.ErrorMsg}}</div>
        {{end}}

        <form action="/login?redirect_uri={{.RedirectURI}}&state={{.State}}" method="POST">
            <input type="hidden" name="redirect_uri" value="{{.RedirectURI}}">
            <input type="hidden" name="state" value="{{.State}}">
            <input type="hidden" name="nonce" value="{{.Nonce}}">
            <div class="form-group">
                <label>工号</label>
                <input type="text" name="employee_id" placeholder="请输入工号 (如: 10086)" required autofocus>
            </div>
            <div class="form-group">
                <label>密码</label>
                <input type="password" name="password" placeholder="请输入密码" required>
            </div>
            <button type="submit" class="btn-primary">登 录</button>
        </form>

        <a href="/change-password" class="btn-secondary" style="margin-top: 5px;">修改登录密码</a>

        <div class="register-box">
            没有账号？或首次登录？<br>
            <a href="/register" class="btn-secondary">前往提交注册申请</a>
        </div>
        
    </div>
</body>
</html>
`

// 2. 美化版注册页面 HTML
const RegisterHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>工号注册申请</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .card { background: white; padding: 35px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); width: 360px; }
        h2 { text-align: center; color: #1a1a1a; margin-top: 0; margin-bottom: 25px; font-size: 20px; }
        .form-group { margin-bottom: 14px; }
        label { display: block; margin-bottom: 6px; font-size: 13px; color: #666; font-weight: 500; }
        input { width: 100%; padding: 10px 12px; border: 1px solid #d9d9d9; border-radius: 6px; font-size: 14px; box-sizing: border-box; transition: all 0.2s; }
        input:focus { border-color: #52c41a; outline: none; box-shadow: 0 0 0 2px rgba(82,196,26,0.1); }
        .btn-success { width: 100%; background: #52c41a; color: white; border: none; padding: 11px; border-radius: 6px; font-size: 15px; font-weight: 500; cursor: pointer; margin-top: 10px; }
        .btn-success:hover { background: #73d13d; }
        .back-link { display: block; text-align: center; margin-top: 18px; color: #1677ff; text-decoration: none; font-size: 13px; }
        .error-msg { background: #fff2f0; border: 1px solid #ffccc7; color: #ff4d4f; padding: 10px 12px; border-radius: 6px; font-size: 13px; margin-bottom: 18px; }
    </style>
</head>
<body>
    <div class="card">
        <h2>首次登录注册申请</h2>

        {{if .ErrorMsg}}
            <div class="error-msg">⚠️ {{.ErrorMsg}}</div>
        {{end}}

        <form action="/register" method="POST">
            <div class="form-group">
                <label>工号</label>
                <input type="text" name="employee_id" placeholder="如: 10086" required>
            </div>
            <div class="form-group">
                <label>真实姓名</label>
                <input type="text" name="name" placeholder="如: 张三" required>
            </div>
            <div class="form-group">
                <label>所属部门</label>
                <input type="text" name="department" placeholder="如: 运维部" required>
            </div>
            <div class="form-group">
                <label>设置密码</label>
                <input type="password" name="password" placeholder="设置您的登录密码" required>
            </div>
            <button type="submit" class="btn-success">提交审核申请</button>
        </form>

        <a href="/login" class="back-link">已有账号？返回登录</a>
    </div>
</body>
</html>
`

// 3. 美化版审核状态提示页面 HTML
const StatusHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>账号状态</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .card { background: white; padding: 35px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); width: 360px; text-align: center; }
        .status-badge { display: inline-block; padding: 6px 16px; border-radius: 20px; font-weight: 600; font-size: 14px; margin: 15px 0; }
        .pending { background: #fffbe6; color: #faad14; border: 1px solid #ffe58f; }
        .approved { background: #f6ffed; color: #52c41a; border: 1px solid #b7eb8f; }
        .info { color: #595959; font-size: 14px; line-height: 1.6; margin-bottom: 20px; }
        .back-btn { display: inline-block; background: #1677ff; color: white; padding: 9px 20px; border-radius: 6px; text-decoration: none; font-size: 14px; }
    </style>
</head>
<body>
    <div class="card">
        <h2 style="margin-top:0;">账号状态结果</h2>
        <p style="color:#8c8c8c; font-size:14px;">工号：<strong>{{.EmployeeID}}</strong>（{{.Name}} - {{.Department}}）</p>
        
        {{if eq .Status "pending"}}
            <div class="status-badge pending">⏳ 正在等待管理员审核</div>
            <div class="info">您的注册申请已提交，请联系管理员审批通过后再登录使用 Open WebUI。</div>
        {{else if eq .Status "approved"}}
            <div class="status-badge approved"> 审核已通过</div>
            <div class="info">您已具备 Open WebUI 访问权限，可以正常登录对话！</div>
        {{end}}

        <a href="/login" class="back-btn">返回登录首页</a>
    </div>
</body>
</html>
`

// 4. 管理员登录验证页 HTML
const AdminLoginHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>管理员后台认证</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .card { background: white; padding: 35px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); width: 320px; }
        h2 { text-align: center; color: #1a1a1a; margin-top: 0; margin-bottom: 25px; font-size: 20px; }
        .form-group { margin-bottom: 16px; }
        label { display: block; margin-bottom: 6px; font-size: 13px; color: #666; font-weight: 500; }
        input { width: 100%; padding: 10px 12px; border: 1px solid #d9d9d9; border-radius: 6px; font-size: 14px; box-sizing: border-box; }
        .btn-primary { width: 100%; background: #1677ff; color: white; border: none; padding: 11px; border-radius: 6px; font-size: 15px; cursor: pointer; margin-top: 8px; }
        .error-msg { background: #fff2f0; border: 1px solid #ffccc7; color: #ff4d4f; padding: 10px 12px; border-radius: 6px; font-size: 13px; margin-bottom: 18px; }
    </style>
</head>
<body>
    <div class="card">
        <h2> 管理员安全验证</h2>

        {{if .ErrorMsg}}
            <div class="error-msg">⚠️ {{.ErrorMsg}}</div>
        {{end}}

        <form action="/admin/login" method="POST">
            <div class="form-group">
                <label>管理员密码</label>
                <input type="password" name="password" placeholder="请输入管理员密码" required autofocus>
            </div>
            <button type="submit" class="btn-primary">进入后台</button>
        </form>
    </div>
</body>
</html>
`

// 5. 管理员全用户管理后台 HTML
const AdminHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>管理员用户管理后台</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; padding: 40px; }
        .container { max-width: 950px; margin: 0 auto; background: white; padding: 30px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); }
        .header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
        h2 { margin: 0; color: #1a1a1a; }
        .btn-logout { color: #ff4d4f; border: 1px solid #ffccc7; background: #fff2f0; padding: 6px 12px; border-radius: 6px; text-decoration: none; font-size: 13px; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px 16px; text-align: left; border-bottom: 1px solid #f0f0f0; font-size: 14px; }
        th { background: #fafafa; color: #595959; font-weight: 600; }
        .tag-pending { color: #faad14; background: #fffbe6; padding: 3px 8px; border-radius: 4px; border: 1px solid #ffe58f; font-size: 12px; }
        .tag-approved { color: #52c41a; background: #f6ffed; padding: 3px 8px; border-radius: 4px; border: 1px solid #b7eb8f; font-size: 12px; }
        .btn-approve { background: #52c41a; color: white; border: none; padding: 5px 10px; border-radius: 4px; cursor: pointer; font-size: 12px; margin-right: 6px; }
        .btn-delete { background: #ff4d4f; color: white; border: none; padding: 5px 10px; border-radius: 4px; cursor: pointer; font-size: 12px; }
        .actions { display: flex; align-items: center; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h2> 管理员用户全量管理后台</h2>
            <a href="/admin/logout" class="btn-logout">退出后台</a>
        </div>
        <table>
            <thead>
                <tr>
                    <th>工号</th>
                    <th>姓名</th>
                    <th>部门</th>
                    <th>假邮箱</th>
                    <th>状态</th>
                    <th>操作</th>
                </tr>
            </thead>
            <tbody>
                {{range .}}
                <tr>
                    <td><strong>{{.EmployeeID}}</strong></td>
                    <td>{{.Name}}</td>
                    <td>{{.Department}}</td>
                    <td>{{.FakeEmail}}</td>
                    <td>
                        {{if eq .Status "pending"}}
                            <span class="tag-pending">待审核</span>
                        {{else if eq .Status "approved"}}
                            <span class="tag-approved">正常</span>
                        {{end}}
                    </td>
                    <td>
                        <div class="actions">
                            {{if eq .Status "pending"}}
                                <form action="/admin/approve" method="POST" style="margin:0;">
                                    <input type="hidden" name="employee_id" value="{{.EmployeeID}}" />
                                    <button type="submit" class="btn-approve">通过审批</button>
                                </form>
                            {{end}}
                            <form action="/admin/delete" method="POST" style="margin:0;" onsubmit="return confirm('确定要彻底删除用户 {{.Name}} (工号: {{.EmployeeID}}) 吗？');">
                                <input type="hidden" name="employee_id" value="{{.EmployeeID}}" />
                                <button type="submit" class="btn-delete">删除</button>
                            </form>
                        </div>
                    </td>
                </tr>
                {{else}}
                <tr>
                    <td colspan="6" style="text-align:center; color:#bfbfbf; padding: 30px 0;">数据库中暂无普通用户。</td>
                </tr>
                {{end}}
            </tbody>
        </table>
        <br>
        <a href="/login" style="color:#1677ff; text-decoration:none; font-size:14px;">← 返回前台登录页</a>
    </div>
</body>
</html>
`

// internal/web/templates.go 末尾追加：

const ChangePasswordHTML = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>修改密码</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0f2f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; }
        .card { background: white; padding: 35px; border-radius: 12px; box-shadow: 0 8px 24px rgba(0,0,0,0.08); width: 340px; }
        h2 { text-align: center; color: #1a1a1a; margin-top: 0; margin-bottom: 25px; font-size: 20px; }
        .form-group { margin-bottom: 16px; }
        label { display: block; margin-bottom: 6px; font-size: 13px; color: #666; font-weight: 500; }
        input { width: 100%; padding: 10px 12px; border: 1px solid #d9d9d9; border-radius: 6px; font-size: 14px; box-sizing: border-box; }
        .btn-primary { width: 100%; background: #1677ff; color: white; border: none; padding: 11px; border-radius: 6px; font-size: 15px; cursor: pointer; margin-top: 8px; }
        .error-msg { background: #fff2f0; border: 1px solid #ffccc7; color: #ff4d4f; padding: 10px 12px; border-radius: 6px; font-size: 13px; margin-bottom: 18px; }
        .success-msg { background: #f6ffed; border: 1px solid #b7eb8f; color: #52c41a; padding: 10px 12px; border-radius: 6px; font-size: 13px; margin-bottom: 18px; }
        .back-link { display: block; text-align: center; margin-top: 18px; color: #1677ff; text-decoration: none; font-size: 13px; }
    </style>
</head>
<body>
    <div class="card">
        <h2>修改登录密码</h2>

        {{if .ErrorMsg}}
            <div class="error-msg">⚠️ {{.ErrorMsg}}</div>
        {{end}}
        {{if .SuccessMsg}}
            <div class="success-msg"> {{.SuccessMsg}}</div>
        {{end}}

        <form action="/change-password" method="POST">
            <div class="form-group">
                <label>工号</label>
                <input type="text" name="employee_id" placeholder="请输入工号" required>
            </div>
            <div class="form-group">
                <label>原密码</label>
                <input type="password" name="old_password" placeholder="请输入原密码" required>
            </div>
            <div class="form-group">
                <label>新密码</label>
                <input type="password" name="new_password" placeholder="请输入新密码" required>
            </div>
            <button type="submit" class="btn-primary">确认修改</button>
        </form>
        <a href="/login" class="back-link">返回登录页</a>
    </div>
</body>
</html>
`
