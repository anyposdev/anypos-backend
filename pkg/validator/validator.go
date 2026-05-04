package validator

import (
	"github.com/anyposdev/anypos-backend/pkg/errors"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate(s any) error {
	if err := validate.Struct(s); err != nil {
		return errors.ErrValidation
	}
	return nil
}

func ValidationErrors(s any) map[string]string {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	validationErrors := make(map[string]string)
	for _, err := range err.(validator.ValidationErrors) {
		validationErrors[err.Field()] = err.Tag()
	}
	return validationErrors
}
