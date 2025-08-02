package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/repository"
)

type Middleware struct {
	repo repository.PostgresDB
}

func New(repo repository.PostgresDB) Middleware {
	return Middleware{
		repo: repo,
	}
}

func (m *Middleware) CheckPermission(permissionName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		
		userIDVal := c.Locals("userID")
		if userIDVal == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": constant.Unauthorized,
			})
		}

		
		userID, ok := userIDVal.(uint)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": constant.Unauthorized,
			})
		}

		
		var user repository.User
		if err := m.repo.DB.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": constant.NotFound,
			})
		}

		
		var role repository.Role
		if err := m.repo.DB.Preload("Permissions").First(&role, user.RoleID).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": constant.Internal,
			})
		}

		
		for _, perm := range role.Permissions {
			if perm.Name == permissionName {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": constant.AccessDenied,
		})
	}
}

