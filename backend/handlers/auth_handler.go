package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"ai-classroom/backend/models"
	"ai-classroom/backend/repositories"
	"ai-classroom/backend/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	UserService      *services.UserService
	JWTService       *services.JWTService
	AuthTokenService *services.AuthTokenService
}

func NewAuthHandler(
	userService *services.UserService,
	jwtService *services.JWTService,
	authTokenService *services.AuthTokenService,
) *AuthHandler {

	return &AuthHandler{
		UserService:      userService,
		JWTService:       jwtService,
		AuthTokenService: authTokenService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {

	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid name, email and password are required",
		})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Password = strings.TrimSpace(req.Password)

	if req.Name == "" ||
		len(req.Password) < 8 ||
		len(req.Password) > 72 {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid registration data",
		})
		return
	}

	user, err := h.UserService.Register(
		c.Request.Context(),
		req,
	)

	if err != nil {

		switch {

		case errors.Is(err, services.ErrInvalidUserData):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid user data",
			})

		case errors.Is(err, services.ErrEmailAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{
				"error": "email already registered",
			})

		default:
			log.Printf("registration failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to register user",
			})
		}

		return
	}

	message := "Registration successful. Check your email for the verification link."

	err = h.AuthTokenService.SendVerificationLink(
		c.Request.Context(),
		user.ID,
		user.Email,
	)

	if err != nil {
		log.Println("verification link delivery failed")

		message = "Account created, but email delivery failed. Please request another verification link."
	}

	c.JSON(http.StatusCreated, models.RegisterResponse{
		Message: message,
		User: models.UserResponse{
			ID:         user.ID,
			Name:       user.Name,
			Email:      user.Email,
			Role:       user.Role,
			IsVerified: user.IsVerified,
		},
	})
}

type EmailRequest struct {
	Email string `json:"email" binding:"required,email,max=255"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" binding:"required,len=64"`
}

type ResetPasswordRequest struct {
	Token string `json:"token" binding:"required,len=64"`

	NewPassword string `json:"new_password" binding:"required,min=8,max=72"`
}

func (h *AuthHandler) ResendVerification(
	c *gin.Context,
) {

	var req EmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid email is required",
		})
		return
	}

	user, err := h.UserService.GetUserByEmail(
		c.Request.Context(),
		req.Email,
	)
	if err != nil {
		log.Printf("user lookup failed: %v", err)
	} else {
		log.Printf("user found: ID=%d, verified=%t",
			user.ID,
			user.IsVerified,
		)
	}

	if err == nil && !user.IsVerified {

		err = h.AuthTokenService.SendVerificationLink(
			c.Request.Context(),
			user.ID,
			user.Email,
		)

		if err != nil {
			log.Printf("verification resend failed: %v", err)
		} else {
			log.Println("verification email sent successfully")
		}

	} else if err != nil &&
		!errors.Is(err, repositories.ErrUserNotFound) {
		log.Println("verification user lookup failed")
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If an eligible account exists, a verification link will be sent.",
	})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {

	var req VerifyEmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid verification token is required",
		})
		return
	}

	err := h.AuthTokenService.VerifyEmail(
		c.Request.Context(),
		req.Token,
	)

	if err != nil {

		if errors.Is(err, repositories.ErrInvalidAuthToken) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid, expired or already used verification link",
			})
			return
		}

		log.Println("email verification failed")

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "email verification failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Email verified successfully. You can now log in.",
	})
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {

	var req EmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid email is required",
		})
		return
	}

	user, err := h.UserService.GetUserByEmail(
		c.Request.Context(),
		req.Email,
	)

	if err == nil && user.IsVerified {

		err = h.AuthTokenService.SendPasswordResetLink(
			c.Request.Context(),
			user.ID,
			user.Email,
		)

		if err != nil {
			log.Println("password reset link delivery not completed")
		}

	} else if err != nil &&
		!errors.Is(err, repositories.ErrUserNotFound) {
		log.Println("password reset user lookup failed")
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "If an eligible account exists, a password reset link will be sent.",
	})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {

	var req ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "valid token and password are required",
		})
		return
	}

	err := h.AuthTokenService.ResetPassword(
		c.Request.Context(),
		req.Token,
		req.NewPassword,
	)

	if err != nil {

		switch {

		case errors.Is(err, repositories.ErrInvalidAuthToken):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid, expired or already used reset link",
			})

		case errors.Is(err, services.ErrInvalidUserData):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "password must contain 8 to 72 bytes",
			})

		default:
			log.Println("password reset failed")

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "password reset failed",
			})
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password reset successful. You can now log in with your new password.",
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	user, err := h.UserService.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		case errors.Is(err, services.ErrUserNotVerified):
			c.JSON(http.StatusForbidden, gin.H{"error": "email is not verified"})
		default:
			log.Printf("login error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		}
		return
	}

	token, err := h.JWTService.GenerateToken(c.Request.Context(), user.ID, user.Role, user.SessionVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Message: "Login successful",
		Token:   token,
		User: models.UserResponse{
			ID:         user.ID,
			Name:       user.Name,
			Email:      user.Email,
			Role:       user.Role,
			IsVerified: user.IsVerified,
		},
	})
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	userID, ok := userIDValue.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user identity"})
		return
	}

	user, err := h.UserService.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		log.Printf("profile error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch profile"})
		return
	}

	c.JSON(http.StatusOK, models.UserResponse{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		Role:       user.Role,
		IsVerified: user.IsVerified,
	})
}
