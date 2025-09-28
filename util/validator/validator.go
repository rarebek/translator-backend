package validator

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	alphaSpaceRegexString  string = "^[a-zA-Z ]+$"
	phoneNumberRegexString string = "^\\+[1-9]\\d{1,14}$"
	uuidRegexString        string = "^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
	numericRegexString     string = "^[0-9]+$"
)

type ErrResponse struct {
	Errors []string `json:"errors"`
}

func New() *validator.Validate {
	validate := validator.New()

	// Using the names which have been specified for JSON representations of structs, rather than normal Go field names
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	validate.RegisterValidation("alpha_space", isAlphaSpace)
	validate.RegisterValidation("phone_number", isPhoneNumber)
	validate.RegisterValidation("uuid", isUUID)
	validate.RegisterValidation("numeric", isNumeric)

	return validate
}

func ToErrResponse(err error) *ErrResponse {
	if fieldErrors, ok := err.(validator.ValidationErrors); ok {
		resp := ErrResponse{
			Errors: make([]string, len(fieldErrors)),
		}

		for i, err := range fieldErrors {
			switch err.Tag() {
			case "required":
				resp.Errors[i] = fmt.Sprintf("%s is a required field", err.Field())
			case "email":
				resp.Errors[i] = fmt.Sprintf("%s must be a valid email address", err.Field())
			case "min":
				resp.Errors[i] = fmt.Sprintf("%s must be a minimum of %s characters long", err.Field(), err.Param())
			case "max":
				resp.Errors[i] = fmt.Sprintf("%s must be a maximum of %s characters long", err.Field(), err.Param())
			case "url":
				resp.Errors[i] = fmt.Sprintf("%s must be a valid URL", err.Field())
			case "alpha_space":
				resp.Errors[i] = fmt.Sprintf("%s can only contain alphabetic and space characters", err.Field())
			case "phone_number":
				resp.Errors[i] = fmt.Sprintf("%s must be a valid E.164 phone number (e.g., +998901234567)", err.Field())
			case "uuid":
				resp.Errors[i] = fmt.Sprintf("%s must be a valid UUID", err.Field())
			case "numeric":
				resp.Errors[i] = fmt.Sprintf("%s must contain only numbers", err.Field())
			case "len":
				resp.Errors[i] = fmt.Sprintf("%s must be exactly %s characters long", err.Field(), err.Param())
			case "datetime":
				if err.Param() == "2006-01-02" {
					resp.Errors[i] = fmt.Sprintf("%s must be a valid date", err.Field())
				} else {
					resp.Errors[i] = fmt.Sprintf("%s must follow %s format", err.Field(), err.Param())
				}
			default:
				resp.Errors[i] = fmt.Sprintf("something wrong on %s; %s", err.Field(), err.Tag())
			}
		}

		return &resp
	}

	return nil
}

func isAlphaSpace(fl validator.FieldLevel) bool {
	reg := regexp.MustCompile(alphaSpaceRegexString)
	return reg.MatchString(fl.Field().String())
}

func isPhoneNumber(fl validator.FieldLevel) bool {
	reg := regexp.MustCompile(phoneNumberRegexString)
	return reg.MatchString(fl.Field().String())
}

func isUUID(fl validator.FieldLevel) bool {
	reg := regexp.MustCompile(uuidRegexString)
	return reg.MatchString(fl.Field().String())
}

func isNumeric(fl validator.FieldLevel) bool {
	reg := regexp.MustCompile(numericRegexString)
	return reg.MatchString(fl.Field().String())
}
