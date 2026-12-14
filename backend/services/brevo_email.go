package services

import (
	"ai-classroom/backend/monitoring"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"
)

func sendBrevoEmail(
	ctx context.Context,
	to, subject, content string,
) error {

	apiKey := os.Getenv("BREVO_API_KEY")
	senderEmail := os.Getenv("BREVO_SENDER_EMAIL")
	senderName := os.Getenv("BREVO_SENDER_NAME")

	if apiKey == "" || senderEmail == "" {
		return fmt.Errorf("Brevo configuration missing")
	}

	if senderName == "" {
		senderName = "AI Classroom"
	}

	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient email")
	}

	sender, err := mail.ParseAddress(senderEmail)
	if err != nil {
		return fmt.Errorf("invalid Brevo sender email")
	}

	if strings.ContainsAny(subject, "\r\n") {
		return fmt.Errorf("invalid email subject")
	}

	payload := map[string]any{
		"sender": map[string]string{
			"name":  senderName,
			"email": sender.Address,
		},
		"to": []map[string]string{
			{"email": recipient.Address},
		},
		"subject":     subject,
		"htmlContent": content,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"https://api.brevo.com/v3/smtp/email",
		bytes.NewReader(body),
	)

	if err != nil {
		return err
	}

	req.Header.Set("api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Transport: monitoring.TracedTransport("Brevo.SendEmail"),
		Timeout:   20 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Brevo request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"Brevo email failed: HTTP %d",
			resp.StatusCode,
		)
	}

	slog.Info(
		"Brevo accepted email request",
		"status", resp.StatusCode,
	)

	return nil
}
