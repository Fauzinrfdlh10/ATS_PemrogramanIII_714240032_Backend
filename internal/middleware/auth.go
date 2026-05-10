package middleware

import (
	"strings"

	"backend/internal/security"
	"backend/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthConfig struct {
	AccessSecret   string
	AdminAllowlist []string
}

type AuthUser struct {
	ID    uint
	Email string
	Role  string
}

func RequireAuth(config AuthConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return utils.Error(c, fiber.StatusUnauthorized, "AUTH_REQUIRED", "missing bearer token", nil)
		}

		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := security.ParseToken(config.AccessSecret, token)
		if err != nil || claims.Type != "access" {
			return utils.Error(c, fiber.StatusUnauthorized, "AUTH_INVALID_TOKEN", "invalid token", nil)
		}

		c.Locals("auth_user", AuthUser{
			ID:    claims.UserID,
			Email: claims.Email,
			Role:  claims.Role,
		})

		return c.Next()
	}
}

func RequireRole(role string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals("auth_user").(AuthUser)
		if !ok {
			return utils.Error(c, fiber.StatusUnauthorized, "AUTH_REQUIRED", "missing auth context", nil)
		}
		if user.Role != role {
			return utils.Error(c, fiber.StatusForbidden, "FORBIDDEN", "insufficient role", nil)
		}

		return c.Next()
	}
}

func AdminAllowlist(allowlist []string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if len(allowlist) == 0 {
			return c.Next()
		}

		ip := c.IP()
		for _, allowed := range allowlist {
			if allowed == ip {
				return c.Next()
			}
		}

		return utils.Error(c, fiber.StatusForbidden, "ADMIN_IP_DENIED", "ip not allowed for admin endpoints", nil)
	}
}

func CurrentUser(c *fiber.Ctx) *AuthUser {
	user, ok := c.Locals("auth_user").(AuthUser)
	if !ok {
		return nil
	}

	return &user
}
