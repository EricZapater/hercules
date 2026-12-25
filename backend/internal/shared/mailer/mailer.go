package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"html"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"time"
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

const (
	maxConcurrentEmails = 16
	smtpDialTimeout     = 10 * time.Second
	smtpSessionTimeout  = 30 * time.Second
)

// TenantSMTPResolver resol la configuració SMTP pròpia d'un tenant si n'hi ha una configurada.
type TenantSMTPResolver func(ctx context.Context, tenantID string) (SMTPConfig, bool)

type SMTPMailer struct {
	cfg      SMTPConfig
	sem      chan struct{}
	wg       *sync.WaitGroup
	resolver TenantSMTPResolver
}

func NewSMTPMailer(cfg SMTPConfig) *SMTPMailer {
	return &SMTPMailer{
		cfg: cfg,
		sem: make(chan struct{}, maxConcurrentEmails),
		wg:  &sync.WaitGroup{},
	}
}

// SetTenantSMTPResolver injecta la resolució de configuració SMTP per tenant.
func (m *SMTPMailer) SetTenantSMTPResolver(r TenantSMTPResolver) {
	m.resolver = r
}

// ForTenant retorna un mailer amb la configuració SMTP pròpia del tenant si en té, o el global en cas contrari.
func (m *SMTPMailer) ForTenant(ctx context.Context, tenantID string) *SMTPMailer {
	if m == nil || m.resolver == nil || strings.TrimSpace(tenantID) == "" {
		return m
	}
	override, ok := m.resolver(ctx, tenantID)
	if !ok || strings.TrimSpace(override.Host) == "" {
		return m
	}
	merged := m.cfg
	merged.Host = override.Host
	if override.Port > 0 {
		merged.Port = override.Port
	}
	merged.User = override.User
	merged.Pass = override.Pass
	if strings.TrimSpace(override.From) != "" {
		merged.From = override.From
	}
	return &SMTPMailer{
		cfg:      merged,
		sem:      m.sem,
		wg:       m.wg,
		resolver: m.resolver,
	}
}

// ForTenantOrDefault resol el mailer específic del tenant si la implementació ho suporta.
func ForTenantOrDefault[T any](ctx context.Context, base T, tenantID string) T {
	if strings.TrimSpace(tenantID) == "" {
		return base
	}
	if ta, ok := any(base).(interface {
		ForTenant(context.Context, string) *SMTPMailer
	}); ok {
		if resolved, ok := any(ta.ForTenant(ctx, tenantID)).(T); ok {
			return resolved
		}
	}
	return base
}

// Shutdown espera que finalitzin els enviaments SMTP en curs fins que expiri ctx.
func (m *SMTPMailer) Shutdown(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	}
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

func sanitizeHeader(v string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(strings.TrimSpace(v))
}

func maskEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 || len(parts[0]) == 0 {
		return "***"
	}
	if len(parts[0]) <= 2 {
		return parts[0][:1] + "***@" + parts[1]
	}
	return parts[0][:2] + "***@" + parts[1]
}

func (m *SMTPMailer) sendAsync(to, subject, htmlBody string) {
	cleanTo := sanitizeHeader(to)
	cleanSubject := sanitizeHeader(subject)
	cleanFrom := sanitizeHeader(m.cfg.From)

	if m.cfg.DisableMail || m.cfg.Host == "" {
		slog.Info("mailer_disabled",
			slog.String("to", maskEmail(cleanTo)),
			slog.String("subject", cleanSubject),
		)
		return
	}
	addrParsed, err := mail.ParseAddress(cleanTo)
	if err != nil {
		slog.Error("mailer_invalid_recipient", slog.Any("error", err))
		return
	}
	recipient := addrParsed.Address

	select {
	case m.sem <- struct{}{}:
	default:
		slog.Warn("mailer_queue_saturated",
			slog.String("to", maskEmail(recipient)),
			slog.String("subject", cleanSubject),
		)
		return
	}

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer func() { <-m.sem }()
		defer func() {
			if r := recover(); r != nil {
				slog.Error("mailer_panic",
					slog.String("to", maskEmail(recipient)),
					slog.Any("panic", r),
				)
			}
		}()

		encodedSubject := mime.QEncoding.Encode("utf-8", cleanSubject)
		msg := strings.Join([]string{
			fmt.Sprintf("From: %s", cleanFrom),
			fmt.Sprintf("To: %s", recipient),
			fmt.Sprintf("Subject: %s", encodedSubject),
			"MIME-Version: 1.0",
			"Content-Type: text/html; charset=UTF-8",
			"",
			htmlBody,
		}, "\r\n")

		if err := m.sendWithTimeout(cleanFrom, recipient, []byte(msg)); err != nil {
			slog.Error("mailer_send_failed",
				slog.String("to", maskEmail(recipient)),
				slog.String("subject", cleanSubject),
				slog.Any("error", err),
			)
		}
	}()
}

func (m *SMTPMailer) sendWithTimeout(from, to string, msg []byte) error {
	addr := net.JoinHostPort(m.cfg.Host, fmt.Sprintf("%d", m.cfg.Port))
	dialer := &net.Dialer{Timeout: smtpDialTimeout}
	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(smtpSessionTimeout))

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if m.cfg.User != "" {
		auth := smtp.PlainAuth("", m.cfg.User, m.cfg.Pass, m.cfg.Host)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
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
