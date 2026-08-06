// internal/wechat/client.go
package wechat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	corpID     string
	corpSecret string
	httpClient *http.Client
}

func NewClient(corpID, corpSecret string) *Client {
	return &Client{
		corpID:     corpID,
		corpSecret: corpSecret,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}

}

type acessTokenResq struct {
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
	AccessToken string `json:"access_token"`
}

type userInfoResp struct {
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
	UserID     string `json:"userid"`
	UserTicket string `json:"user_ticket"`
}

type userDetailResq struct {
	ErrCode    int     `json:"errcode"`
	ErrMsg     string  `json:"errmsg"`
	UserID     string  `json:"userid"`
	Name       string  `json:"name"`
	Department []int64 `json:"department"`
}

type deptDetailResp struct {
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
	Department struct {
		ID   int64  `json:"id"`
		Name string `json:"name"` // 部门真实名称 (如: 财务部)
	} `json:"department"`
}

type WeChatUser struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

func (c *Client) GetUserInfoByCode(code string) (*WeChatUser, error) {

	if c.corpID == "" || c.corpSecret == "" {
		return nil, fmt.Errorf("企业微信 CorpID 或 Secret 未配置")
	}

	tokenURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s", c.corpID, c.corpSecret)
	resp, err := c.httpClient.Get(tokenURL)

	if err != nil {
		return nil, fmt.Errorf("请求企微 Token 失败: %v", err)
	}

	defer resp.Body.Close()

	var tokenData acessTokenResq

	if err := json.NewDecoder(resp.Body).Decode(&tokenData); err != nil {
		return nil, fmt.Errorf("解析企微 Token 响应失败(非标准JSON): %v", err)
	}

	if tokenData.ErrCode != 0 {
		return nil, fmt.Errorf("企微 Token 报错: %s", tokenData.ErrMsg)
	}

	// 根据 Code 查工号 UserId
	userURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/auth/getuserinfo?access_token=%s&code=%s", tokenData.AccessToken, code)
	userResp, err := c.httpClient.Get(userURL)
	if err != nil {
		return nil, fmt.Errorf("请求企微 UserId 失败: %v", err)
	}
	defer userResp.Body.Close()

	var userData userInfoResp

	if err := json.NewDecoder(resp.Body).Decode(&userData); err != nil {
		return nil, fmt.Errorf("解析企微 userid 响应失败(非标准JSON): %v", err)
	}
	if userData.UserID == "" {
		return nil, fmt.Errorf("未能获取到企微 UserId")
	}

	detailURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/user/get?access_token=%s&userid=%s", tokenData.AccessToken, userData.UserID)
	detailResq, err := c.httpClient.Get(detailURL)

	name := userData.UserID
	deptName := "TCAE"

	if err == nil {
		defer detailResq.Body.Close()

		var detailData userDetailResq
		if err := json.NewDecoder(detailResq.Body).Decode(&detailData); err == nil {
			if detailData.Name != "" {
				name = detailData.Name
			}

			if len(detailData.Department) > 0 {
				deptID := detailData.Department[0]
				deptURL := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/department/get?access_token=%s&id=%d", tokenData.AccessToken, deptID)

				if dResp, err := c.httpClient.Get(deptURL); err == nil {
					defer dResp.Body.Close()
					var deptData deptDetailResp
					if err := json.NewDecoder(dResp.Body).Decode(&deptData); err == nil && deptData.Department.Name != "" {
						deptName = deptData.Department.Name
					}
				}
			}
		}
	}

	return &WeChatUser{
		EmployeeID: userData.UserID,
		Name:       name,
		Department: deptName,
	}, nil

}
