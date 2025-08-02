package userhandler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/server/middleware"
	"github.com/sepehr/mediahub/service/userservice"
	"github.com/sepehr/mediahub/validator"
)

type Handler struct {
	userSvc userservice.Service
}

func New(userSvc userservice.Service) Handler {
	return Handler{
		userSvc: userSvc,
	}
}

func (h Handler) SetUserRoutes(app *fiber.App, authMiddleware middleware.AuthMiddleware) {
	authGroup := app.Group("/auth")
	authGroup.Post("/login", h.Login)
	authGroup.Post("/register", h.Register)

	userGroup := app.Group("/user")
	userGroup.Use(authMiddleware.Authenticate())
	userGroup.Get("/profile", h.Profile)
	userGroup.Put("/update", h.Update)
	userGroup.Delete("/delete", h.Delete)

}

// @Summary ورود کاربر
// @Description ورود کاربر با ایمیل و رمز عبور
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body dto.LoginReq true "اطلاعات ورود"
// @Success 200 {object} dto.LoginRes
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/login [post]
func (h Handler) Login(c *fiber.Ctx) error {
	user := dto.LoginReq{}
	err := c.BodyParser(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	vErr := validator.ValidateLogin(user)
	if vErr != nil {
		var appErr *errs.AppError
		if errors.As(vErr, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
	}
	res, err := h.userSvc.Login(user)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(401).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(res)
}

// @Summary ثبت‌نام کاربر
// @Description ثبت‌نام کاربر جدید
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body dto.RegisterReq true "اطلاعات ثبت‌نام"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /auth/register [post]
func (h Handler) Register(c *fiber.Ctx) error {
	user := dto.RegisterReq{}
	err := c.BodyParser(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	vErr := validator.ValidateRegister(user)
	if vErr != nil {
		var appErr *errs.AppError
		if errors.As(vErr, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
	}
	err = h.userSvc.Register(user)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(401).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(201).JSON(fiber.Map{
		"message": "User registered successfully",
	})
}

// @Summary مشاهده پروفایل
// @Description مشاهده اطلاعات پروفایل کاربر
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.ProfileRes
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /user/profile [get]
func (h Handler) Profile(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}
	user, err := h.userSvc.Profile(userID)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(user)
}

// @Summary ویرایش پروفایل
// @Description ویرایش اطلاعات پروفایل کاربر
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user body dto.UpdateReq true "اطلاعات ویرایش"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /user/update [put]
func (h Handler) Update(c *fiber.Ctx) error {
	user := dto.UpdateReq{}
	userId, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}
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
	err = h.userSvc.UpdateUser(userId, user)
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
// @Description حذف حساب کاربری
// @Tags User
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /user/delete [delete]
func (h Handler) Delete(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"error": "User not authenticated",
		})
	}
	err := h.userSvc.DeleteUser(userID)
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
