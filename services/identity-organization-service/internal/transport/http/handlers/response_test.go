package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpresponse "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/transport/http/dto/response"
	"github.com/gin-gonic/gin"
)

func TestRespond(t *testing.T) {
	tests := []struct {
		name        string
		statusCode  int
		wantSuccess bool
	}{
		{
			name:        "success response",
			statusCode:  http.StatusCreated,
			wantSuccess: true,
		},
		{
			name:       "error response",
			statusCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)

			Respond(ctx, tt.statusCode, "result", nil)

			if recorder.Code != tt.statusCode {
				t.Fatalf("got status %d, want %d", recorder.Code, tt.statusCode)
			}

			var body httpresponse.APIResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Success != tt.wantSuccess {
				t.Fatalf("got success %t, want %t", body.Success, tt.wantSuccess)
			}
			if body.Message != "result" {
				t.Fatalf("got message %q, want %q", body.Message, "result")
			}
		})
	}
}
