// Package validator ini basically pembungkus go-playground/validator biar
// handler dapet pesan error yang enak dibaca manusia, bukan raw
// validator.FieldError yang bikin pusing kalo langsung ditampilin ke user.
package validator

import (
	"fmt"
	"strings"
	"sync"

	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/go-playground/validator/v10"
)

var (
	once     sync.Once
	instance *validator.Validate
)

func get() *validator.Validate {
	once.Do(func() {
		instance = validator.New()
	})
	return instance
}

// Struct bakal ngecek struct s sesuai tag validate-nya. Kalau ada yang
// ga lolos, balikin satu *apperror.AppError yang isinya gabungan pesan
// error dari semua field yang bermasalah — jadi gak perlu loop manual lagi.
func Struct(s interface{}) *apperror.AppError {
	if err := get().Struct(s); err != nil {
		if fieldErrs, ok := err.(validator.ValidationErrors); ok {
			return apperror.Validation(formatErrors(fieldErrs))
		}
		return apperror.Validation(err.Error())
	}
	return nil
}

func formatErrors(errs validator.ValidationErrors) string {
	messages := make([]string, 0, len(errs))
	for _, fe := range errs {
		messages = append(messages, describe(fe))
	}
	return strings.Join(messages, "; ")
}

func describe(fe validator.FieldError) string {
	field := fe.Field()
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	case "eqfield":
		return fmt.Sprintf("%s must match %s", field, fe.Param())
	default:
		return fmt.Sprintf("%s is invalid (%s)", field, fe.Tag())
	}
}
