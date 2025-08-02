package adminhandler

import (
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/constant"
	"github.com/sepehr/mediahub/pkg/errs"
	"github.com/sepehr/mediahub/validator"
)

// @Summary حذف فایل (ادمین)
// @Description حذف فایل مدیا توسط ادمین (نیاز به مجوز media:delete)
// @Tags Admin Media
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "شناسه فایل"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/media/{id}/delete [delete]
func (h Handler) DeleteMedia(c *fiber.Ctx) error {
	mediaID := c.Params("id")

	err := h.adminSvc.DeleteMedia(c.Context(), mediaID)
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
	return c.JSON(fiber.Map{
		"message": "media deleted",
	})
}

// @Summary ویرایش فایل (ادمین)
// @Description ویرایش فایل مدیا توسط ادمین (نیاز به مجوز media:update)
// @Tags Admin Media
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
// @Failure 403 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /admin/media/{id}/update [put]
func (h Handler) UpdateMedia(c *fiber.Ctx) error {
	mediaID := c.Params("id")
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
		return c.Status(fiber.ErrUnprocessableEntity.Code).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	err = h.adminSvc.UpdateMedia(c.Context(), c, req, fileHeader, mediaID)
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
	return c.JSON(fiber.Map{
		"message": "media updated",
	})
}
