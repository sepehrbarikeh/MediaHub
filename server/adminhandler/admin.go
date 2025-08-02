package adminhandler

import (
	"errors"
	"fmt"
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
	acl      middleware.Middleware
}

func New(adminSvc adminservice.Service, acl middleware.Middleware) Handler {
	return Handler{
		adminSvc: adminSvc,
		acl:      acl,
	}
}

func (h Handler) SetAdminRoutes(app *fiber.App, authMiddleware middleware.AuthMiddleware) {
	adminGroup := app.Group("/admin", authMiddleware.Authenticate())

	adminGroup.Get("/", h.acl.CheckPermission(constant.PermUserList), h.AllUsers)
	adminGroup.Get("/:id", h.acl.CheckPermission(constant.PermUserView), h.GetUser)
	adminGroup.Put("/:id/update", h.acl.CheckPermission(constant.PermUserUpdate), h.UpdateUser)
	adminGroup.Delete("/:id/delete", h.acl.CheckPermission(constant.PermUserDelete), h.DeleteUser)
	adminGroup.Post("/:id/change-role", h.acl.CheckPermission(constant.PermUserRoleUpdate), h.ChangeRole)
	adminGroup.Delete("/media/:id/delete", h.acl.CheckPermission(constant.PermMediaDelete), h.DeleteMedia)
	adminGroup.Put("/media/:id/update", h.acl.CheckPermission(constant.PermMediaUpdate), h.UpdateMedia)
}

// @Summary لیست همه کاربران
// @Description دریافت لیست تمام کاربران (نیاز به مجوز user:list)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.User
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/ [get]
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

// @Summary مشاهده کاربر
// @Description مشاهده اطلاعات کاربر خاص (نیاز به مجوز user:view)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه کاربر"
// @Success 200 {object} dto.User
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/{id} [get]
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

// @Summary ویرایش کاربر
// @Description ویرایش اطلاعات کاربر (نیاز به مجوز user:update)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه کاربر"
// @Param user body dto.UpdateReq true "اطلاعات ویرایش"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/{id}/update [put]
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

// @Summary حذف کاربر
// @Description حذف کاربر (نیاز به مجوز user:delete)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه کاربر"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/{id}/delete [delete]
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

// @Summary تغییر نقش کاربر
// @Description تغییر نقش کاربر (نیاز به مجوز user:role:update)
// @Tags Admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه کاربر"
// @Param role body dto.ChangeRole true "شناسه نقش جدید"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/{id}/change-role [post]
func (h Handler) ChangeRole(c *fiber.Ctx) error {
	id := c.Params("id")
	role := dto.ChangeRole{}
	err := c.BodyParser(&role)
	if err != nil {
		c.Status(400).JSON(fiber.Map{
			"error": "bad request",
		})
	}

	fmt.Println(id, role)

	err = h.adminSvc.ChangeRole(id, role.RoleID)
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		return c.Status(appErr.StatusCode).JSON(fiber.Map{
			"error": appErr.Message,
			"code":  appErr.Code,
		})
	}
	return c.JSON(fiber.Map{
		"message": "user role updated",
	})
}
