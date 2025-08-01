package adminhandler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/server/middleware"
	"github.com/sepehr/mediahub/service/adminservice"
	"github.com/sepehr/mediahub/validator"
)

type Handler struct {
	adminSvc adminservice.Service
}

func New(adminSvc adminservice.Service) Handler {
	return Handler{
		adminSvc: adminSvc,
	}
}

func (h Handler) SetAdminRoutes(app *fiber.App, authMiddleware middleware.AuthMiddleware) {
	adminGroup := app.Group("/admin", authMiddleware.Authenticate())

	adminGroup.Get("/", h.AllUsers)
	adminGroup.Get("/:id", h.GetUser)
	adminGroup.Put("/:id/update", h.UpdateUser)
	adminGroup.Delete("/:id/delete", h.DeleteUser)
	adminGroup.Post("/:id/change-role", h.ChangeRole)
}

func (h Handler) AllUsers(c *fiber.Ctx) error {
	users, err := h.adminSvc.AllUsers()
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(constant.BadRequest)
	}

	return c.JSON(users)
}

func (h Handler) GetUser(c *fiber.Ctx) error {
	userID := c.Params("id")

	user, err := h.adminSvc.GetUser(userID)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(constant.BadRequest)
	}
	return c.JSON(user)
}

func (h Handler) UpdateUser(c *fiber.Ctx) error {
	user := dto.UpdateReq{}
	userId := c.Params("id")
	err := c.BodyParser(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	vErr := validator.ValidateUpdate(user)
	if vErr != nil {
		var appErr *errs.AppError
		if errors.As(vErr, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
	}
	err = h.adminSvc.EditUser(userId, user)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(200).JSON(fiber.Map{
		"message": "user updated",
	})
}

func (h Handler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	user, err := strconv.Atoi(id)
	userID := uint(user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": constant.BadRequest,
		})
	}
	err = h.adminSvc.DeleteUser(userID)

	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		c.Status(400).JSON(fiber.Map{
			"error": "bad request",
		})
	}
	return c.JSON(fiber.Map{
		"message": "user deleted",
	})
}

func (h Handler) ChangeRole(c *fiber.Ctx) error {
	return nil
}
