package request

import "testing"

func TestRegisterRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		wantErr bool
	}{
		{
			name: "valid request",
			request: RegisterRequest{
				Email:    "user@example.com",
				FullName: "Example User",
				Password: "password123",
			},
		},
		{
			name: "invalid email",
			request: RegisterRequest{
				Email:    "not-an-email",
				FullName: "Example User",
				Password: "password123",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoginRequestValidateRequiresPassword(t *testing.T) {
	err := (LoginRequest{Email: "user@example.com"}).Validate()
	if err == nil {
		t.Fatal("Validate() succeeded with an empty password")
	}
}
