package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"
)

type EmailService struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func NewEmailService(
	host, port, username, password, from string,
) *EmailService {

	return &EmailService{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

func (s *EmailService) SendEmail(
	ctx context.Context,
	to, subject, content string,
) error {

	if os.Getenv("BREVO_API_KEY") != "" {
		return sendBrevoEmail(ctx, to, subject, content)
	}

	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid email subject")
	}

	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address")
	}

	sender, err := mail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("invalid sender address")
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		20*time.Second,
	)
	defer cancel()

	address := net.JoinHostPort(s.Host, s.Port)

	dialer := net.Dialer{}

	conn, err := dialer.DialContext(
		ctx,
		"tcp",
		address,
	)
	if err != nil {
		return fmt.Errorf("SMTP connection failed: %w", err)
	}
	defer conn.Close()

	deadline, _ := ctx.Deadline()

	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}

	stop := context.AfterFunc(ctx, func() {
		conn.Close()
	})
	defer stop()

	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		return fmt.Errorf("SMTP client failed: %w", err)
	}
	defer client.Close()

	// Require encrypted SMTP communication.
	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP STARTTLS is not supported")
	}

	err = client.StartTLS(&tls.Config{
		ServerName: s.Host,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return fmt.Errorf("SMTP TLS failed: %w", err)
	}

	auth := smtp.PlainAuth(
		"",
		s.Username,
		s.Password,
		s.Host,
	)

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP authentication failed: %w", err)
	}

	if err := client.Mail(sender.Address); err != nil {
		return fmt.Errorf("SMTP sender failed: %w", err)
	}

	if err := client.Rcpt(recipient.Address); err != nil {
		return fmt.Errorf("SMTP recipient failed: %w", err)
	}

	message := strings.Join([]string{
		"From: " + sender.String(),
		"To: " + recipient.String(),
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		content,
	}, "\r\n")

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP data failed: %w", err)
	}

	if _, err := writer.Write([]byte(message)); err != nil {
		return fmt.Errorf("SMTP write failed: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("SMTP delivery failed: %w", err)
	}

	// Message has been accepted by the SMTP server.
	_ = client.Quit()

	return nil
}

func (s *EmailService) SendVerificationLink(
	ctx context.Context,
	to, link string,
) error {

	content := fmt.Sprintf(`
		<h2>Welcome to AI Classroom</h2>

		<p>Thank you for registering.</p>

		<p>Please verify your email address
		to activate your account.</p>

		<p>
			<a href="%s"
			   style="background:#2563eb;
			   color:white;
			   padding:12px 24px;
			   text-decoration:none;
			   border-radius:6px;">
				Verify Email Address
			</a>
		</p>

		<p>This link expires in 30 minutes.</p>

		<p>If you did not register,
		please ignore this email.</p>

		<p>Regards,<br>AI Classroom Team</p>
	`, html.EscapeString(link))

	return s.SendEmail(
		ctx,
		to,
		"AI Classroom - Verify Email",
		content,
	)
}

func (s *EmailService) SendPasswordResetLink(
	ctx context.Context,
	to, link string,
) error {

	content := fmt.Sprintf(`
		<h2>Reset Your Password</h2>

		<p>We received a password reset request
		for your AI Classroom account.</p>

		<p>
			<a href="%s"
			   style="background:#2563eb;
			   color:white;
			   padding:12px 24px;
			   text-decoration:none;
			   border-radius:6px;">
				Reset Password
			</a>
		</p>

		<p>This link expires in 15 minutes.</p>

		<p>If you did not request a password reset,
		please ignore this email.</p>

		<p>Regards,<br>AI Classroom Team</p>
	`, html.EscapeString(link))

	return s.SendEmail(
		ctx,
		to,
		"AI Classroom - Reset Password",
		content,
	)
}
