package request

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBindAndValidate(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		target  any
		wantErr bool
	}{
		{
			name:   "valid registration",
			body:   `{"email":"user@example.com","full_name":"Example User","password":"password123"}`,
			target: &RegisterRequest{},
		},
		{
			name:    "invalid registration email",
			body:    `{"email":"not-an-email","full_name":"Example User","password":"password123"}`,
			target:  &RegisterRequest{},
			wantErr: true,
		},
		{
			name:    "login requires password",
			body:    `{"email":"user@example.com"}`,
			target:  &LoginRequest{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			ctx.Request.Header.Set("Content-Type", "application/json")

			err := BindAndValidate(ctx, tt.target)
			if (err != nil) != tt.wantErr {
				t.Fatalf("BindAndValidate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
