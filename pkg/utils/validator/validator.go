package validator

import (
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

// Init инициализирует валидатор
func Init() {
	validate = validator.New()
}

// Validate выполняет валидацию структуры
func Validate(data interface{}) error {
	if validate == nil {
		Init()
	}
	return validate.Struct(data)
}

// GetValidator возвращает экземпляр валидатора
func GetValidator() *validator.Validate {
	if validate == nil {
		Init()
	}
	return validate
}
