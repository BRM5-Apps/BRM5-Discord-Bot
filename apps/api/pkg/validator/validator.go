package validator

import (
	"reflect"
	"strconv"

	"github.com/gin-gonic/gin/binding"
	govalidator "github.com/go-playground/validator/v10"
)

type customValidator struct {
	validator *govalidator.Validate
}

func Setup() error {
	v := govalidator.New()
	if err := v.RegisterValidation("discord_snowflake", validateSnowflake); err != nil {
		return err
	}

	binding.Validator = &customValidator{validator: v}
	return nil
}

func (cv *customValidator) ValidateStruct(obj interface{}) error {
	if kindOfData(obj) == reflect.Struct {
		return cv.validator.Struct(obj)
	}
	return nil
}

func (cv *customValidator) Engine() interface{} {
	return cv.validator
}

func kindOfData(data interface{}) reflect.Kind {
	value := reflect.ValueOf(data)
	for value.Kind() == reflect.Ptr {
		value = value.Elem()
	}
	return value.Kind()
}

func validateSnowflake(fl govalidator.FieldLevel) bool {
	raw := fl.Field().String()
	if len(raw) < 17 || len(raw) > 20 {
		return false
	}
	_, err := strconv.ParseUint(raw, 10, 64)
	return err == nil
}
