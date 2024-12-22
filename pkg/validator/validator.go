package validator

import (
	"fmt"

	"github.com/go-playground/validator"
)

func Validate(s interface{}) []string {
	validate := validator.New()

	var errMsgs []string
	if err := validate.Struct(s); err != nil {
		valErrs := err.(validator.ValidationErrors)
		for _, fieldErr := range valErrs {
			errMsgs = append(errMsgs, fmt.Sprintf("Error in field '%s' in %s:%s", fieldErr.Field(), fieldErr.Namespace(), fieldErr.ActualTag()))
		}
	}
	return errMsgs
}
