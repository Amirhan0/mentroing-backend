package validation

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validate *validator.Validate
	once     sync.Once
)

// GetValidator возвращает единственный экземпляр валидатора
func GetValidator() *validator.Validate {
	once.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())

		// Используем json теги как имена полей в ошибках
		validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := fld.Tag.Get("json")
			if name == "" || name == "-" {
				return fld.Name
			}
			// Убираем опции типа omitempty
			return strings.Split(name, ",")[0]
		})

		// Регистрируем кастомные валидаторы
		registerPasswordValidations(validate)
	})

	return validate
}

// registerPasswordValidations регистрация кастомной валидации пароля
func registerPasswordValidations(v *validator.Validate) {
	// Кастомный валидатор для пароля
	v.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		if len(password) < 8 {
			return false
		}

		hasUpper := false
		hasLower := false
		hasDigit := false
		hasSpecial := false

		for _, ch := range password {
			switch {
			case 'A' <= ch && ch <= 'Z':
				hasUpper = true
			case 'a' <= ch && ch <= 'z':
				hasLower = true
			case '0' <= ch && ch <= '9':
				hasDigit = true
			case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:',.<>?/~`", ch):
				hasSpecial = true
			}
		}

		return hasUpper && hasLower && hasDigit && hasSpecial
	})
}

// Validate выполняет валидацию и возвращает локализованные ошибки
func Validate(structure any) error {
	if err := GetValidator().Struct(structure); err != nil {
		// Проверяем, что это ValidationErrors
		validationErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return err
		}

		// Конвертируем в локализованные ошибки
		errors := extractErrors(validationErrors)
		if len(errors) == 0 {
			return nil
		}

		return &ValidationErrors{
			Errors: errors,
		}
	}

	return nil
}

// extractErrors конвертирует validator.ValidationErrors в map с локализованными сообщениями
func extractErrors(errs validator.ValidationErrors) map[string]string {
	out := make(map[string]string, len(errs))

	for _, e := range errs {
		fieldName := e.Field() // Используем json тег (уже настроен в RegisterTagNameFunc)

		// Получаем локализованное сообщение для тега
		msg := getLocalizedMessage(e)

		out[fieldName] = msg
	}

	return out
}

// getLocalizedMessage возвращает локализованное сообщение для ошибки
func getLocalizedMessage(e validator.FieldError) string {
	tag := e.Tag()
	param := e.Param()

	// Ищем сообщение для тега
	template, ok := TagMessages[tag]
	if !ok {
		// Если нет шаблона, возвращаем техническое сообщение
		return fmt.Sprintf("Ошибка валидации поля (тег: %s)", tag)
	}

	// Если в шаблоне есть %s, подставляем параметр
	if strings.Contains(template, "%s") {
		return fmt.Sprintf(template, param)
	}

	return template
}

// ValidationErrors - кастомная ошибка для валидации
type ValidationErrors struct {
	Errors map[string]string `json:"errors"`
}

func (e *ValidationErrors) Error() string {
	return "validation failed"
}
