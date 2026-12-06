// mailer 包通过基于 TLS 的 SMTP 发送验证码。
package mailer

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
)

// Config 描述 SMTP 账户配置。
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	FromName string
	Subject  string
}

// Mailer 发送纯文本验证邮件。
type Mailer struct {
	cfg Config
}

// New 返回一个 Mailer。
func New(cfg Config) *Mailer {
	if cfg.Port == 0 {
		cfg.Port = 465
	}
	if cfg.Subject == "" {
		cfg.Subject = "注册验证码"
	}
	return &Mailer{cfg: cfg}
}

// SendCode 将验证码发送到目标地址。
func (m *Mailer) SendCode(to, code string) error {
	if m.cfg.Host == "" || m.cfg.Username == "" {
		return fmt.Errorf("mailer: smtp is not configured")
	}

	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	msg := []byte("From: " + m.cfg.FromName + " <" + m.cfg.Username + ">\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + m.cfg.Subject + "\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		"您的验证码为:" + code + "(五分钟内有效)\r\n")

	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName: m.cfg.Host,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return fmt.Errorf("mailer: connect: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return fmt.Errorf("mailer: new client: %w", err)
	}
	defer client.Close()

	if err := client.Auth(smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)); err != nil {
		return fmt.Errorf("mailer: auth: %w", err)
	}
	if err := client.Mail(m.cfg.Username); err != nil {
		return fmt.Errorf("mailer: mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("mailer: rcpt to: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("mailer: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: close data: %w", err)
	}
	return client.Quit()
}
