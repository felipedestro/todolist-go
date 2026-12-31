package password

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var (
	ErrPasswordTooShort       = errors.New("a senha deve conter pelo menos 8 caracteres")
	ErrPasswordTooLong        = errors.New("a senha não deve exceder 72 bytes")
	ErrPasswordMissingUpper   = errors.New("precisa conter uma letra maiúscula")
	ErrPasswordMissingLower   = errors.New("precisa conter uma letra minúscula")
	ErrPasswordMissingNumber  = errors.New("precisa conter um número")
	ErrPasswordMissingSpecial = errors.New("precisa conter um caracter especial")
)

func Validate(password string) error {
	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	if len(password) > 72 {
		return ErrPasswordTooLong
	}

	if utf8.RuneCountInString(password) < 8 {
		return ErrPasswordTooShort
	}

	for _, letter := range password {
		if unicode.IsUpper(letter) {
			hasUpper = true
		}

		if unicode.IsLower(letter) {
			hasLower = true
		}

		if unicode.IsDigit(letter) {
			hasNumber = true
		}

		if unicode.IsSymbol(letter) || unicode.IsPunct(letter) {
			hasSpecial = true
		}
	}

	if !hasUpper {
		return ErrPasswordMissingUpper
	}

	if !hasLower {
		return ErrPasswordMissingLower
	}

	if !hasNumber {
		return ErrPasswordMissingNumber
	}

	if !hasSpecial {
		return ErrPasswordMissingSpecial
	}

	return nil
}
