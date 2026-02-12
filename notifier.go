package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Notify 发送通知
func Notify(results []*MonitorResult, config *Config) error {
	// 如果没有失败的结果，且配置只通知失败，则不发送通知
	hasFailure := false
	for _, r := range results {
		if !r.Success {
			hasFailure = true
			break
		}
	}

	if !hasFailure {
		return nil
	}

	// 钉钉通知
	if config.Notification.Dingtalk.Enabled {
		if err := notifyDingtalk(results, &config.Notification.Dingtalk); err != nil {
			fmt.Printf("钉钉通知失败: %v\n", err)
		}
	}

	// 微信通知
	if config.Notification.Wechat.Enabled {
		if err := notifyWechat(results, &config.Notification.Wechat); err != nil {
			fmt.Printf("微信通知失败: %v\n", err)
		}
	}

	return nil
}

// DingtalkMessage 钉钉消息结构
type DingtalkMessage struct {
	MsgType  string            `json:"msgtype"`
	Text     DingtalkText      `json:"text"`
	At       DingtalkAt        `json:"at,omitempty"`
}

type DingtalkText struct {
	Content string `json:"content"`
}

type DingtalkAt struct {
	AtMobiles []string `json:"atMobiles,omitempty"`
	IsAtAll   bool     `json:"isAtAll"`
}

// notifyDingtalk 发送钉钉通知
func notifyDingtalk(results []*MonitorResult, config *DingtalkConfig) error {
	// 构建消息内容
	var content bytes.Buffer
	content.WriteString(fmt.Sprintf("%s - 备份监控报告\n", config.Keyword))
	content.WriteString(fmt.Sprintf("时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	for _, r := range results {
		if r.Success {
			content.WriteString(fmt.Sprintf("✅ [%s] %s\n", r.Alias, r.Message))
		} else {
			content.WriteString(fmt.Sprintf("❌ [%s] %s\n", r.Alias, r.Message))
		}
	}

	// 添加签名
	webhook := config.Webhook
	if config.Secret != "" {
		timestamp := strconv.FormatInt(time.Now().UnixNano()/1e6, 10)
		stringToSign := timestamp + "\n" + config.Secret
		h := hmac.New(sha256.New, []byte(config.Secret))
		h.Write([]byte(stringToSign))
		signature := url.QueryEscape(base64.StdEncoding.EncodeToString(h.Sum(nil)))
		webhook = webhook + "&timestamp=" + timestamp + "&sign=" + signature
	}

	message := DingtalkMessage{
		MsgType: "text",
		Text: DingtalkText{
			Content: content.String(),
		},
		At: DingtalkAt{
			IsAtAll: true,
		},
	}

	return sendDingtalk(webhook, message)
}

// sendDingtalk 发送钉钉消息
func sendDingtalk(webhook string, message DingtalkMessage) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	resp, err := http.Post(webhook, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("钉钉API返回错误: %s", string(body))
	}

	return nil
}

// WechatMessage 微信消息结构
type WechatMessage struct {
	Touser   string `json:"touser"`
	Msgtype  string `json:"msgtype"`
	Agentid  int    `json:"agentid"`
	Text     WechatText `json:"text"`
	Unsafe   bool   `json:"unsafe,omitempty"`
}

type WechatText struct {
	Content string `json:"content"`
}

// notifyWechat 发送微信通知
func notifyWechat(results []*MonitorResult, config *WechatConfig) error {
	// 获取access token
	token, err := getWechatAccessToken(config)
	if err != nil {
		return err
	}

	// 构建消息内容
	var content bytes.Buffer
	content.WriteString("备份监控报告\n")
	content.WriteString(fmt.Sprintf("时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	for _, r := range results {
		if r.Success {
			content.WriteString(fmt.Sprintf("✅ [%s] %s\n", r.Alias, r.Message))
		} else {
			content.WriteString(fmt.Sprintf("❌ [%s] %s\n", r.Alias, r.Message))
		}
	}

	message := WechatMessage{
		Touser:  config.ToUser,
		Msgtype: "text",
		Agentid: config.AgentID,
		Text: WechatText{
			Content: content.String(),
		},
	}

	url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/message/send?access_token=%s", token)
	return sendWechat(url, message)
}

// getWechatAccessToken 获取微信access token
func getWechatAccessToken(config *WechatConfig) (string, error) {
	url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/gettoken?corpid=%s&corpsecret=%s",
		config.CorpID, config.Secret)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		Errcode int    `json:"errcode"`
		Errmsg  string `json:"errmsg"`
		Access  string `json:"access_token"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}

	if result.Errcode != 0 {
		return "", fmt.Errorf("微信API错误: %s", result.Errmsg)
	}

	return result.Access, nil
}

// sendWechat 发送微信消息
func sendWechat(url string, message WechatMessage) error {
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("微信API返回错误: %s", string(body))
	}

	return nil
}
