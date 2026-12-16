package dtos

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var dtoValidator = newDTOValidator()

func newDTOValidator() *validator.Validate {
	dtoValidator := validator.New()
	dtoValidator.RegisterTagNameFunc(func(field reflect.StructField) string {
		for _, tagName := range []string{"query", "json"} {
			if tag := strings.SplitN(field.Tag.Get(tagName), ",", 2)[0]; tag != "" && tag != "-" {
				return tag
			}
		}
		return field.Name
	})
	return dtoValidator
}

func validateStruct(value any) error {
	err := dtoValidator.Struct(value)
	if err == nil {
		return nil
	}

	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return err
	}

	var validationErrors []string
	for _, fieldError := range fieldErrors {
		validationErrors = append(validationErrors, fmt.Sprintf(
			"%s (%s): %s",
			fieldError.Field(),
			fieldError.Tag(),
			validationMessage(fieldError),
		))
	}
	return errors.New(strings.Join(validationErrors, "; "))
}

func validationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return ""
	case "required_with":
		return "is required when the related field is provided"
	case "min", "gte":
		return fmt.Sprintf("must be at least %s", fieldError.Param())
	case "max", "lte":
		return fmt.Sprintf("must be at most %s", fieldError.Param())
	case "datetime":
		return "must be a date formatted as DD-MM-YYYY"
	case "uuid":
		return "must be a valid UUID"
	default:
		return fmt.Sprintf("failed validation: %s", fieldError.Tag())
	}
}
