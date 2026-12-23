package mailer

import (
	"fmt"
	"html"
	"log"
	"net/smtp"
	"strings"
)

// Sender permet enviar correus electrònics (i mockejar-los en tests).
type Sender interface {
	SendWelcome(to, name, lang, tempPassword, loginURL string)
	SendPasswordReset(to, name, lang, resetURL string)
	SendEmailChangeVerification(to, name, lang, verifyURL string)
}

type SMTPConfig struct {
	Host        string
	Port        int
	User        string
	Pass        string
	From        string
	DisableMail bool
}

type SMTPMailer struct {
	cfg SMTPConfig
}

func NewSMTPMailer(cfg SMTPConfig) *SMTPMailer {
	return &SMTPMailer{cfg: cfg}
}

func (m *SMTPMailer) SendWelcome(to, name, lang, tempPassword, loginURL string) {
	subject, body := buildWelcomeEmail(name, lang, tempPassword, loginURL)
	m.sendAsync(to, subject, body)
}

func (m *SMTPMailer) SendPasswordReset(to, name, lang, resetURL string) {
	subject, body := buildResetEmail(name, lang, resetURL)
	m.sendAsync(to, subject, body)
}

func (m *SMTPMailer) SendEmailChangeVerification(to, name, lang, verifyURL string) {
	subject, body := buildEmailChangeEmail(name, lang, verifyURL)
	m.sendAsync(to, subject, body)
}

func (m *SMTPMailer) sendAsync(to, subject, htmlBody string) {
	if m.cfg.DisableMail || m.cfg.Host == "" {
		log.Printf("[MAILER DISABLED] to=%s subject=%q", to, subject)
		return
	}
	go func() {
		addr := fmt.Sprintf("%s:%d", m.cfg.Host, m.cfg.Port)
		msg := strings.Join([]string{
			fmt.Sprintf("From: %s", m.cfg.From),
			fmt.Sprintf("To: %s", to),
			fmt.Sprintf("Subject: %s", subject),
			"MIME-Version: 1.0",
			"Content-Type: text/html; charset=UTF-8",
			"",
			htmlBody,
		}, "\r\n")

		var auth smtp.Auth
		if m.cfg.User != "" {
			auth = smtp.PlainAuth("", m.cfg.User, m.cfg.Pass, m.cfg.Host)
		}
		if err := smtp.SendMail(addr, auth, m.cfg.From, []string{to}, []byte(msg)); err != nil {
			log.Printf("[MAILER ERROR] to=%s subject=%q err=%v", to, subject, err)
		}
	}()
}

func buildWelcomeEmail(name, lang, tempPassword, loginURL string) (string, string) {
	safeName := html.EscapeString(name)
	safeURL := html.EscapeString(loginURL)
	safePass := html.EscapeString(tempPassword)

	switch lang {
	case "es":
		return "Bienvenido/a a Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>Se ha creado tu cuenta. Contraseña temporal: <strong>%s</strong></p><p>Accede aquí y cámbiala en tu primer inicio de sesión: <a href="%s">%s</a></p>`, safeName, safePass, safeURL, safeURL)
	case "en":
		return "Welcome to Hercules",
			fmt.Sprintf(`<p>Hello %s,</p><p>Your account has been created. Temporary password: <strong>%s</strong></p><p>Sign in here and change it on your first login: <a href="%s">%s</a></p>`, safeName, safePass, safeURL, safeURL)
	default:
		return "Benvingut/da a Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>S'ha creat el teu compte. Contrasenya temporal: <strong>%s</strong></p><p>Accedeix aquí i canvia-la al primer inici de sessió: <a href="%s">%s</a></p>`, safeName, safePass, safeURL, safeURL)
	}
}

func buildResetEmail(name, lang, resetURL string) (string, string) {
	safeName := html.EscapeString(name)
	safeURL := html.EscapeString(resetURL)

	switch lang {
	case "es":
		return "Restablece tu contraseña — Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>Haz clic en este enlace de un solo uso (caduca en 60 minutos) para restablecer tu contraseña:</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	case "en":
		return "Reset your password — Hercules",
			fmt.Sprintf(`<p>Hello %s,</p><p>Click this one-time link (expires in 60 minutes) to reset your password:</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	default:
		return "Restableix la teva contrasenya — Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>Fes clic en aquest enllaç d'un sol ús (caduca en 60 minuts) per restablir la teva contrasenya:</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	}
}

func buildEmailChangeEmail(name, lang, verifyURL string) (string, string) {
	safeName := html.EscapeString(name)
	safeURL := html.EscapeString(verifyURL)

	switch lang {
	case "es":
		return "Confirma tu nuevo correo — Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>Confirma tu nueva dirección de correo haciendo clic en este enlace (caduca en 60 minutos):</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	case "en":
		return "Confirm your new email — Hercules",
			fmt.Sprintf(`<p>Hello %s,</p><p>Confirm your new email address by clicking this link (expires in 60 minutes):</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	default:
		return "Confirma el teu nou correu — Hercules",
			fmt.Sprintf(`<p>Hola %s,</p><p>Confirma la teva nova adreça de correu fent clic en aquest enllaç (caduca en 60 minuts):</p><p><a href="%s">%s</a></p>`, safeName, safeURL, safeURL)
	}
}
