package password

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{
			name:     "senha válida",
			password: "Abc123@#",
			wantErr:  nil,
		},
		{
			name:     "sem letra maiúscula",
			password: "abc123@#",
			wantErr:  ErrPasswordMissingUpper,
		},
		{
			name:     "sem número",
			password: "Abcdef@#",
			wantErr:  ErrPasswordMissingNumber,
		},
		{
			name:     "sem letra minúscula",
			password: "ABC123@#",
			wantErr:  ErrPasswordMissingLower,
		},
		{
			name:     "senha válida com Unicode",
			password: "Ábc123@é",
			wantErr:  nil,
		},
		{
			name:     "sem caractere especial",
			password: "Abcd1234",
			wantErr:  ErrPasswordMissingSpecial,
		},
		{
			name:     "com menos de 8 caracteres",
			password: "Abc123@",
			wantErr:  ErrPasswordTooShort,
		},
		{
			name:     "exatamente 72 bytes",
			password: "Ab1@" + strings.Repeat("a", 68),
			wantErr:  nil,
		},
		{
			name:     "acima de 72 bytes",
			password: "Ab1@" + strings.Repeat("a", 69),
			wantErr:  ErrPasswordTooLong,
		},
		{
			name:     "vazia",
			password: "",
			wantErr:  ErrPasswordTooShort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.password)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Validate() retornou erro = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}
