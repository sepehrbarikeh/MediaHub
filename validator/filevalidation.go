package validator

import (

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/sepehr/mediahub/dto"
)

func FileValidate(m dto.UploadMedia) error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.Title, validation.Required, validation.Length(3, 100)),
		validation.Field(&m.Description, validation.Required, validation.Length(10, 500)),
		validation.Field(&m.FileName, validation.Required),
		validation.Field(&m.FilePath, validation.Required),
		validation.Field(&m.MimeType, validation.Required, validation.In(
			"image/jpeg", "image/png", "image/gif", "video/mp4", "video/webm",
		).Error("File type not allowed")),
	)
}
