package email

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"
)

// Config SMTP 发信配置
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// Sender 邮件发送器
type Sender struct {
	cfg Config
}

// NewSender 创建邮件发送器
func NewSender(cfg Config) *Sender {
	return &Sender{cfg: cfg}
}

// Send 发送纯文本邮件到 to
func (s *Sender) Send(to []string, subject, body string) error {
	if s.cfg.Host == "" {
		return fmt.Errorf("smtp host 未配置")
	}
	if len(to) == 0 {
		return fmt.Errorf("收件人为空")
	}
	// 防邮件头注入
	if strings.ContainsAny(s.cfg.From, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("邮件头包含非法字符")
	}
	for _, addr := range to {
		if addr == "" || strings.ContainsAny(addr, "\r\n") {
			return fmt.Errorf("收件人地址非法")
		}
	}
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)

	// 构造邮件内容（含必要头），主题与正文用 base64 编码以支持中文
	headers := []string{
		fmt.Sprintf("From: %s", s.cfg.From),
		fmt.Sprintf("To: %s", strings.Join(to, ", ")),
		fmt.Sprintf("Subject: =?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte(subject))),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: base64",
		"",
		base64.StdEncoding.EncodeToString([]byte(body)),
	}
	msg := strings.Join(headers, "\r\n")

	// QQ 邮箱 465 端口使用隐式 TLS
	tlsConf := &tls.Config{ServerName: s.cfg.Host}
	conn, err := tls.Dial("tcp", addr, tlsConf)
	if err != nil {
		return fmt.Errorf("tls dial %s: %w", addr, err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("new smtp client: %w", err)
	}
	defer client.Close()

	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err = client.Mail(s.cfg.From); err != nil {
		return fmt.Errorf("mail from: %w", err)
	}
	for _, r := range to {
		if err = client.Rcpt(r); err != nil {
			return fmt.Errorf("rcpt to %s: %w", r, err)
		}
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("data: %w", err)
	}
	if _, err = w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("write body: %w", err)
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("close data: %w", err)
	}
	return nil
}
