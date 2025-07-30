package validator

import (
	"fmt"
	"regexp"

	"github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/sepehr/mediahub/dto"
	"github.com/sepehr/mediahub/pkg/errs"
)


func ValidateRegister(req dto.RegisterReq) error {
	
	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required, validation.Length(3, 50)),
		validation.Field(&req.Email, validation.Required, is.Email),
		validation.Field(&req.Password, validation.Required, validation.Match(regexp.MustCompile(`^[A-Za-z0-9@!#$%&*]{8,}$`))),
	); err != nil {
		return errs.UnUnprocessable(err.Error(),err)
	}
	return nil
}


func ValidateLogin(req dto.LoginReq) error {
	
	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Email, validation.Required,is.Email),
		validation.Field(&req.Password, validation.Required, validation.Match(regexp.MustCompile(`^[A-Za-z0-9@!#$%&*]{8,}$`))),
	); err != nil {
		fmt.Println(err)
		return errs.UnUnprocessable(err.Error(),err)
	}
	return nil
}

func ValidateUpdate(req dto.UpdateReq) error {
	
	if err := validation.ValidateStruct(&req,
		validation.Field(&req.Name, validation.Required, validation.Length(3, 50)),
		validation.Field(&req.Email, validation.Required,is.Email),
	); err != nil {
		fmt.Println(err)
		return errs.UnUnprocessable(err.Error(),err)
	}
	return nil
}
