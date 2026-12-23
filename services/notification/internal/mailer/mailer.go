package mailer

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"

	"github.com/tharunn0/E-Commerce-Go/services/notification/internal/config"
	"go.uber.org/zap"
	gomail "gopkg.in/gomail.v2"
)

//go:embed templates/*
var templatesFS embed.FS

type Mailer struct {
	dialer *gomail.Dialer
	from   string
	logger *zap.Logger
}

func NewMailer(cfg config.SMTPConfig, logger *zap.Logger) *Mailer {
	d := gomail.NewDialer(cfg.Host, cfg.Port, cfg.User, cfg.Pass)
	return &Mailer{
		dialer: d,
		from:   cfg.From,
		logger: logger,
	}
}

func (m *Mailer) SendOrderEmail(to string, subject string, templateName string, data interface{}) error {
	tmpl, err := template.ParseFS(templatesFS, "templates/"+templateName)
	if err != nil {
		m.logger.Error("Failed to parse email template",
			zap.String("template", templateName),
			zap.String("to", to),
			zap.Error(err),
		)
		return fmt.Errorf("failed to parse template %s: %w", templateName, err)
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		m.logger.Error("Failed to execute email template",
			zap.String("template", templateName),
			zap.String("to", to),
			zap.Error(err),
		)
		return fmt.Errorf("failed to execute template %s: %w", templateName, err)
	}

	msg := gomail.NewMessage()
	msg.SetHeader("From", m.from)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", body.String())

	if err := m.dialer.DialAndSend(msg); err != nil {
		m.logger.Error("Failed to send email via SMTP",
			zap.String("to", to),
			zap.String("subject", subject),
			zap.String("template", templateName),
			zap.Error(err),
		)
		return fmt.Errorf("failed to send email via SMTP: %w", err)
	}

	m.logger.Info("Email sent successfully",
		zap.String("to", to),
		zap.String("subject", subject),
		zap.String("template", templateName),
	)
	return nil
}
