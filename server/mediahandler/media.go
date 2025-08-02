package mediahandler

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/server/middleware"
	"github.com/sepehr/mediahub/service/mediaservice"
	"github.com/sepehr/mediahub/validator"
)

type Handler struct {
	mediaSvc mediaservice.Service
}

func New(mediaSvc mediaservice.Service) Handler {
	return Handler{
		mediaSvc: mediaSvc,
	}
}
func (h Handler) SetMediaRoutes(app *fiber.App, authMiddleware middleware.AuthMiddleware) {
	mediaGroup := app.Group("/media", authMiddleware.Authenticate())

	mediaGroup.Post("/", h.Upload)
	mediaGroup.Get("/get-all", h.GetAll)
	mediaGroup.Put("/:id/update", h.Update)
	mediaGroup.Delete("/:id/delete", h.Delete)
	mediaGroup.Get("/:id/download", h.Download)
}

// @Summary آپلود فایل
// @Description آپلود فایل مدیا
// @Tags Media
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param title formData string true "عنوان فایل"
// @Param description formData string false "توضیحات فایل"
// @Param file formData file true "فایل"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /media/ [post]
func (h Handler) Upload(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	title := c.FormValue("title")
	description := c.FormValue("description")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constant.BadRequest)
	}

	fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileHeader.Filename)

	savePath := fmt.Sprintf("./uploads/%s", fileName)

	req := dto.UploadMedia{
		Title:       title,
		Description: description,
		FileName:    fileName,
		FilePath:    savePath,
		MimeType:    fileHeader.Header.Get("Content-Type"),
	}

	err = validator.FileValidate(req)
	if err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": err,
		})
	}

	err = h.mediaSvc.UploadMedia(c.Context(), req, userID)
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

	uploadPath := "./uploads"

	err = os.MkdirAll(uploadPath, os.ModePerm)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, constant.Internal)
	}

	if err := c.SaveFile(fileHeader, savePath); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, constant.Internal)
	}

	return c.SendStatus(fiber.StatusCreated)
}

// @Summary لیست فایل‌ها
// @Description دریافت لیست تمام فایل‌های کاربر
// @Tags Media
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.Media
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /media/get-all [get]
func (h Handler) GetAll(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	media, err := h.mediaSvc.GetAll(c.Context(), userID)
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
	return c.JSON(media)
}

// @Summary ویرایش فایل
// @Description ویرایش اطلاعات فایل مدیا
// @Tags Media
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه فایل"
// @Param title formData string true "عنوان فایل"
// @Param description formData string false "توضیحات فایل"
// @Param file formData file true "فایل"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /media/{id}/update [put]
func (h Handler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Locals("userID").(uint)
	title := c.FormValue("title")
	description := c.FormValue("description")
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, constant.BadRequest)
	}
	fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileHeader.Filename)
	savePath := fmt.Sprintf("./uploads/%s", fileName)
	err = h.mediaSvc.UpdateMedia(c.Context(), c, dto.UploadMedia{
		Title:       title,
		Description: description,
		FileName:    fileName,
		FilePath:    savePath,
		MimeType:    fileHeader.Header.Get("Content-Type"),
	}, fileHeader, id, userID)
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
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Media updated successfully",
	})
}

// @Summary حذف فایل
// @Description حذف فایل مدیا
// @Tags Media
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه فایل"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /media/{id}/delete [delete]
func (h Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Locals("userID").(uint)
	err := h.mediaSvc.DeleteMedia(c.Context(), id, userID)
	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Media deleted successfully",
	})
}

// @Summary دانلود فایل
// @Description دانلود فایل مدیا
// @Tags Media
// @Accept json
// @Produce octet-stream
// @Security BearerAuth
// @Param id path string true "شناسه فایل"
// @Success 200 {file} file
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /media/{id}/download [get]
func (h Handler) Download(c *fiber.Ctx) error {
	medID := c.Params("id")
	userID := c.Locals("userID").(uint)

	file, err := h.mediaSvc.Download(c.Context(), medID, userID)

	if err != nil {
		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			return c.Status(appErr.StatusCode).JSON(fiber.Map{
				"error": appErr.Message,
				"code":  appErr.Code,
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendFile(file.FilePath)
}
