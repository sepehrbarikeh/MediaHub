package validator

import (
	"fmt"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/errs"
)

// Custom email validation that works offline - improved regex
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func validateEmailFormat(value interface{}) error {
	email, ok := value.(string)
	if !ok {
		return fmt.Errorf("email must be a string")
	}

	// Check for consecutive dots
	if regexp.MustCompile(`\.\.`).MatchString(email) {
		return fmt.Errorf("invalid email format - consecutive dots not allowed")
	}

	// Check for dots at start or end of local part
	if regexp.MustCompile(`^\.|\.@|@\.|\.$`).MatchString(email) {
		return fmt.Errorf("invalid email format - dots not allowed at start or end")
	}

	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}
	return nil
}

func ValidateRegister(req dto.RegisterReq) error {

	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required, validation.Length(3, 50)),
		validation.Field(&req.Email, validation.Required, validation.By(validateEmailFormat)),
		validation.Field(&req.Password, validation.Required, validation.Match(regexp.MustCompile(`^[A-Za-z0-9@!#$%&*]{8,}$`))),
	); err != nil {
		return errs.UnUnprocessable(err.Error(), err)
	}
	return nil
}

func ValidateLogin(req dto.LoginReq) error {

	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Email, validation.Required, validation.By(validateEmailFormat)),
		validation.Field(&req.Password, validation.Required, validation.Match(regexp.MustCompile(`^[A-Za-z0-9@!#$%&*]{8,}$`))),
	); err != nil {

		return errs.UnUnprocessable(err.Error(), err)
	}
	return nil
}

func ValidateUpdate(req dto.UpdateReq) error {

	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required, validation.Length(3, 50)),
		validation.Field(&req.Email, validation.Required, validation.By(validateEmailFormat)),
	); err != nil {
		fmt.Println(err)
		return errs.UnUnprocessable(err.Error(), err)
	}
	return nil
}
