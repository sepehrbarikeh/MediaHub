package validator

import (
	"fmt"
	"regexp"

	"github.com/go-ozzo/ozzo-validation/v4"
	"github.com/sepehr/mediahub/dto"
)


func ValidateRegisterRequest(req dto.RegisterReq) error {
	
	if err := validation.ValidateStruct(&req,
		// Name cannot be empty, and the length must between 3 and 50
		validation.Field(&req.Name, validation.Required, validation.Length(3, 50)),
		// password cannot be empty, and the length must between 5 and 50
		validation.Field(&req.Password, validation.Required, validation.Match(regexp.MustCompile(`^[A-Za-z0-9@!#$%&*]{8,}$`))),
	); err != nil {
		return fmt.Errorf("invalid data")
	}

	return nil
}


