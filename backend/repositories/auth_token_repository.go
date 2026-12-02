package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ai-classroom/backend/models"
)

var (
	ErrInvalidAuthToken = errors.New("invalid or expired token")
	ErrTokenCooldown    = errors.New("please wait before requesting another link")
	ErrInvalidPurpose   = errors.New("invalid token purpose")
)

func (r *UserRepository) SaveAuthToken(
	ctx context.Context,
	token *models.AuthToken,
) error {

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock user to prevent simultaneous token requests.
	var verified bool

	err = tx.QueryRowContext(ctx,
		`SELECT is_verified FROM users
		 WHERE id = $1 FOR UPDATE`,
		token.UserID,
	).Scan(&verified)

	if err != nil {
		return err
	}

	switch token.Purpose {
	case models.PurposeEmailVerification:
		if verified {
			return ErrInvalidPurpose
		}
	case models.PurposePasswordReset:
		if !verified {
			return ErrInvalidPurpose
		}
	default:
		return ErrInvalidPurpose
	}

	// Enforce a 60-second resend cooldown.
	var recent bool

	err = tx.QueryRowContext(ctx,
		`SELECT EXISTS (
			SELECT 1 FROM auth_tokens
			WHERE user_id = $1
			AND purpose = $2
			AND created_at > NOW() - INTERVAL '60 seconds'
		)`,
		token.UserID,
		token.Purpose,
	).Scan(&recent)

	if err != nil {
		return err
	}

	if recent {
		return ErrTokenCooldown
	}

	// Invalidate previous unused tokens of the same purpose.
	_, err = tx.ExecContext(ctx,
		`UPDATE auth_tokens
		 SET used_at = NOW()
		 WHERE user_id = $1
		 AND purpose = $2
		 AND used_at IS NULL`,
		token.UserID,
		token.Purpose,
	)

	if err != nil {
		return err
	}

	// Store the new hashed token.
	_, err = tx.ExecContext(ctx,
		`INSERT INTO auth_tokens
		(user_id, token_hash, purpose, expires_at)
		VALUES ($1, $2, $3, $4)`,
		token.UserID,
		token.TokenHash,
		token.Purpose,
		token.ExpiresAt,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *UserRepository) GetAuthToken(
	ctx context.Context,
	tokenHash string,
	purpose string,
) (*models.AuthToken, error) {

	var token models.AuthToken

	err := r.DB.QueryRowContext(ctx,
		`SELECT id, user_id, token_hash, purpose,
		        expires_at, used_at, created_at
		 FROM auth_tokens
		 WHERE token_hash = $1
		 AND purpose = $2
		 AND used_at IS NULL
		 AND expires_at > NOW()`,
		tokenHash,
		purpose,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.Purpose,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidAuthToken
	}

	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *UserRepository) ConsumeAuthToken(
	ctx context.Context,
	tokenHash string,
	purpose string,
	passwordHash string,
) error {

	token, err := r.GetAuthToken(ctx, tokenHash, purpose)
	if err != nil {
		return err
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var verified bool

	err = tx.QueryRowContext(ctx,
		`SELECT is_verified FROM users
		 WHERE id = $1 FOR UPDATE`,
		token.UserID,
	).Scan(&verified)

	if err != nil {
		return err
	}

	if purpose == models.PurposeEmailVerification && verified {
		return ErrInvalidAuthToken
	}

	if purpose == models.PurposePasswordReset && !verified {
		return ErrInvalidAuthToken
	}

	// Atomically consume the valid token.
	result, err := tx.ExecContext(ctx,
		`UPDATE auth_tokens
		 SET used_at = NOW()
		 WHERE id = $1
		 AND user_id = $2
		 AND purpose = $3
		 AND used_at IS NULL
		 AND expires_at > NOW()`,
		token.ID,
		token.UserID,
		purpose,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows != 1 {
		return ErrInvalidAuthToken
	}

	switch purpose {

	case models.PurposeEmailVerification:

		_, err = tx.ExecContext(ctx,
			`UPDATE users
			 SET is_verified = TRUE,
			     updated_at = NOW()
			 WHERE id = $1`,
			token.UserID,
		)

	case models.PurposePasswordReset:

		if passwordHash == "" {
			return errors.New("password hash is required")
		}

		_, err = tx.ExecContext(ctx,
			`UPDATE users
			 SET password_hash = $1,
			     updated_at = NOW(),
				 session_version = session_version + 1
			 WHERE id = $2`,
			passwordHash,
			token.UserID,
		)

	default:
		return ErrInvalidPurpose
	}

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *UserRepository) DeleteExpiredAuthTokens(
	ctx context.Context,
) error {

	_, err := r.DB.ExecContext(ctx,
		`DELETE FROM auth_tokens
		 WHERE expires_at < $1`,
		time.Now().Add(-24*time.Hour),
	)

	return err
}
