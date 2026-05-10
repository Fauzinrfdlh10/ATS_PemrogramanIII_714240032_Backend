package services

import (
	"time"

	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/middleware"
	"backend/internal/models"
	"backend/internal/repositories"
	"backend/internal/security"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg      config.Config
	userRepo *repositories.UserRepository
}

type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token,omitempty"`
	TokenType    string      `json:"token_type"`
	ExpiresIn    int         `json:"expires_in"`
	User         models.User `json:"user"`
}

func NewAuthService(cfg config.Config, userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{cfg: cfg, userRepo: userRepo}
}

func (s *AuthService) Login(payload dto.LoginRequest) (*AuthResponse, error) {
	user, err := s.userRepo.FindByEmail(payload.Email)
	if err != nil {
		return nil, middleware.NewAppError(fiber.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", "invalid credentials", nil)
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(payload.Password)) != nil {
		return nil, middleware.NewAppError(fiber.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", "invalid credentials", nil)
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(user)

	return s.issueTokens(user)
}

func (s *AuthService) Refresh(payload dto.RefreshRequest) (*AuthResponse, error) {
	claims, err := security.ParseToken(s.cfg.JWTRefreshSecret, payload.RefreshToken)
	if err != nil || claims.Type != "refresh" {
		return nil, middleware.NewAppError(fiber.StatusUnauthorized, "AUTH_INVALID_REFRESH", "invalid refresh token", nil)
	}

	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, middleware.NewAppError(fiber.StatusUnauthorized, "AUTH_INVALID_REFRESH", "user not found", nil)
	}

	return s.issueTokens(user)
}

func (s *AuthService) issueTokens(user *models.User) (*AuthResponse, error) {
	accessToken, accessExpiry, err := security.GenerateToken(
		s.cfg.JWTSecret,
		user.ID,
		user.Email,
		user.Role,
		"access",
		time.Duration(s.cfg.JWTAccessTTLMinutes)*time.Minute,
	)
	if err != nil {
		return nil, err
	}

	refreshToken, _, err := security.GenerateToken(
		s.cfg.JWTRefreshSecret,
		user.ID,
		user.Email,
		user.Role,
		"refresh",
		time.Duration(s.cfg.JWTRefreshTTLHours)*time.Hour,
	)
	if err != nil {
		return nil, err
	}

	safeUser := *user
	safeUser.PasswordHash = ""

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(time.Until(accessExpiry).Seconds()),
		User:         safeUser,
	}, nil
}

func HashPassword(password string) (string, error) {
	raw, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(raw), err
}
