package services

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"ai-classroom/backend/models"
	"ai-classroom/backend/repositories"

	"golang.org/x/crypto/bcrypt"
)

type AuthTokenService struct {
	Repo        *repositories.UserRepository
	Email       *EmailService
	FrontendURL string
}

func NewAuthTokenService(
	repo *repositories.UserRepository,
	email *EmailService,
	frontendURL string,
) *AuthTokenService {

	return &AuthTokenService{
		Repo:        repo,
		Email:       email,
		FrontendURL: strings.TrimRight(frontendURL, "/"),
	}
}

func (s *AuthTokenService) SendVerificationLink(
	ctx context.Context,
	userID int64,
	email string,
) error {

	return s.createAndSendToken(
		ctx,
		userID,
		email,
		models.PurposeEmailVerification,
		30*time.Minute,
	)
}

func (s *AuthTokenService) SendPasswordResetLink(
	ctx context.Context,
	userID int64,
	email string,
) error {

	return s.createAndSendToken(
		ctx,
		userID,
		email,
		models.PurposePasswordReset,
		15*time.Minute,
	)
}

func (s *AuthTokenService) createAndSendToken(
	ctx context.Context,
	userID int64,
	email string,
	purpose string,
	duration time.Duration,
) error {

	base, err := url.Parse(s.FrontendURL)
	if err != nil || base.Host == "" ||
		base.User != nil ||
		base.RawQuery != "" ||
		base.Fragment != "" {
		return errors.New("invalid frontend URL")
	}

	local := base.Hostname() == "localhost" ||
		base.Hostname() == "127.0.0.1"

	if base.Scheme != "https" &&
		!(local && base.Scheme == "http") {
		return errors.New("frontend URL must use HTTPS")
	}

	rawToken, err := GenerateSecureToken()
	if err != nil {
		return err
	}

	token := &models.AuthToken{
		UserID:    userID,
		TokenHash: HashSecureToken(rawToken),
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(duration),
	}

	if err := s.Repo.SaveAuthToken(ctx, token); err != nil {
		return err
	}

	switch purpose {

	case models.PurposeEmailVerification:

		link := fmt.Sprintf(
			"%s/verify-email#token=%s",
			s.FrontendURL,
			rawToken,
		)

		return s.Email.SendVerificationLink(
			ctx,
			email,
			link,
		)

	case models.PurposePasswordReset:

		link := fmt.Sprintf(
			"%s/reset-password#token=%s",
			s.FrontendURL,
			rawToken,
		)

		return s.Email.SendPasswordResetLink(
			ctx,
			email,
			link,
		)

	default:
		return repositories.ErrInvalidPurpose
	}
}

func validTokenFormat(token string) bool {

	if len(token) != 64 {
		return false
	}

	_, err := hex.DecodeString(token)

	return err == nil
}

func (s *AuthTokenService) VerifyEmail(
	ctx context.Context,
	rawToken string,
) error {

	if !validTokenFormat(rawToken) {
		return repositories.ErrInvalidAuthToken
	}

	return s.Repo.ConsumeAuthToken(
		ctx,
		HashSecureToken(rawToken),
		models.PurposeEmailVerification,
		"",
	)
}

func (s *AuthTokenService) ResetPassword(
	ctx context.Context,
	rawToken string,
	newPassword string,
) error {

	if !validTokenFormat(rawToken) {
		return repositories.ErrInvalidAuthToken
	}

	newPassword = strings.TrimSpace(newPassword)

	if len(newPassword) < 8 ||
		len(newPassword) > 72 {
		return ErrInvalidUserData
	}

	tokenHash := HashSecureToken(rawToken)

	// Validate before performing expensive password hashing.
	_, err := s.Repo.GetAuthToken(
		ctx,
		tokenHash,
		models.PurposePasswordReset,
	)
	if err != nil {
		return err
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(newPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	return s.Repo.ConsumeAuthToken(
		ctx,
		tokenHash,
		models.PurposePasswordReset,
		string(passwordHash),
	)
}
