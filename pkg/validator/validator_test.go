package validator

import (
	"testing"
)

func TestValidator_RequiredField(t *testing.T) {
	type TestStruct struct {
		Name string `json:"name" validate:"required"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - field present",
			input:   TestStruct{Name: "John"},
			wantErr: false,
		},
		{
			name:    "invalid - field empty",
			input:   TestStruct{Name: ""},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_EmailField(t *testing.T) {
	type TestStruct struct {
		Email string `json:"email" validate:"required,email"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid email",
			input:   TestStruct{Email: "test@example.com"},
			wantErr: false,
		},
		{
			name:    "invalid email - no @",
			input:   TestStruct{Email: "testexample.com"},
			wantErr: true,
		},
		{
			name:    "invalid email - no domain",
			input:   TestStruct{Email: "test@"},
			wantErr: true,
		},
		{
			name:    "invalid email - no TLD",
			input:   TestStruct{Email: "test@example"},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_PasswordField(t *testing.T) {
	type TestStruct struct {
		Password string `json:"password" validate:"required,password"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid password",
			input:   TestStruct{Password: "Password123"},
			wantErr: false,
		},
		{
			name:    "invalid - too short",
			input:   TestStruct{Password: "Pass1"},
			wantErr: true,
		},
		{
			name:    "invalid - no uppercase",
			input:   TestStruct{Password: "password123"},
			wantErr: true,
		},
		{
			name:    "invalid - no lowercase",
			input:   TestStruct{Password: "PASSWORD123"},
			wantErr: true,
		},
		{
			name:    "invalid - no digit",
			input:   TestStruct{Password: "PasswordABC"},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_MinMaxField(t *testing.T) {
	type TestStruct struct {
		Name string `json:"name" validate:"required,min=2,max=10"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - within range",
			input:   TestStruct{Name: "John"},
			wantErr: false,
		},
		{
			name:    "invalid - too short",
			input:   TestStruct{Name: "J"},
			wantErr: true,
		},
		{
			name:    "invalid - too long",
			input:   TestStruct{Name: "JohnJacobJingleheimer"},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_PhoneField(t *testing.T) {
	type TestStruct struct {
		Phone string `json:"phone" validate:"omitempty,phone"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - international format",
			input:   TestStruct{Phone: "+12345678901"},
			wantErr: false,
		},
		{
			name:    "valid - local format",
			input:   TestStruct{Phone: "1234567890"},
			wantErr: false,
		},
		{
			name:    "valid - empty (omitempty)",
			input:   TestStruct{Phone: ""},
			wantErr: false,
		},
		{
			name:    "invalid - too short",
			input:   TestStruct{Phone: "123456"},
			wantErr: true,
		},
		{
			name:    "invalid - contains letters",
			input:   TestStruct{Phone: "123456789a"},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_URLField(t *testing.T) {
	type TestStruct struct {
		URL string `json:"url" validate:"required,url"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - https",
			input:   TestStruct{URL: "https://example.com/video.mp4"},
			wantErr: false,
		},
		{
			name:    "valid - http",
			input:   TestStruct{URL: "http://example.com/video.mp4"},
			wantErr: false,
		},
		{
			name:    "invalid - no protocol",
			input:   TestStruct{URL: "example.com/video.mp4"},
			wantErr: true,
		},
		{
			name:    "invalid - empty",
			input:   TestStruct{URL: ""},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_OneOfField(t *testing.T) {
	type TestStruct struct {
		Level string `json:"level" validate:"required,oneof=free basic premium"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - free",
			input:   TestStruct{Level: "free"},
			wantErr: false,
		},
		{
			name:    "valid - basic",
			input:   TestStruct{Level: "basic"},
			wantErr: false,
		},
		{
			name:    "valid - premium",
			input:   TestStruct{Level: "premium"},
			wantErr: false,
		},
		{
			name:    "invalid - not in list",
			input:   TestStruct{Level: "enterprise"},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_GteField(t *testing.T) {
	type TestStruct struct {
		Price float64 `json:"price" validate:"required,gte=0"`
		Days  int     `json:"days" validate:"required,gte=1"`
	}

	tests := []struct {
		name    string
		input   TestStruct
		wantErr bool
	}{
		{
			name:    "valid - positive values",
			input:   TestStruct{Price: 9.99, Days: 30},
			wantErr: false,
		},
		{
			name:    "valid - zero price",
			input:   TestStruct{Price: 0, Days: 30},
			wantErr: false,
		},
		{
			name:    "invalid - zero days",
			input:   TestStruct{Price: 9.99, Days: 0},
			wantErr: true,
		},
	}

	v := Get()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.Struct(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Struct() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFormatValidationErrors(t *testing.T) {
	type TestStruct struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,password"`
	}

	v := Get()
	err := v.Struct(TestStruct{Email: "invalid", Password: "short"})

	if err == nil {
		t.Error("Expected validation errors")
		return
	}

	errors := FormatValidationErrors(err)
	if len(errors) < 2 {
		t.Errorf("FormatValidationErrors() count = %v, want at least 2", len(errors))
	}

	// Check that errors have field names
	for _, ve := range errors {
		if ve.Field == "" {
			t.Error("FormatValidationErrors() field should not be empty")
		}
		if ve.Message == "" {
			t.Error("FormatValidationErrors() message should not be empty")
		}
	}
}
