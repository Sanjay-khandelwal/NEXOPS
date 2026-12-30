package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
	"github.com/gin-gonic/gin"
)

type fakeContainerLister struct {
	containers []domain.Container
	err        error
	all        bool
	deadline   time.Time
	hasLimit   bool
}

func (s *fakeContainerLister) ListContainers(ctx context.Context, all bool) ([]domain.Container, error) {
	s.all = all
	s.deadline, s.hasLimit = ctx.Deadline()
	return s.containers, s.err
}

func TestContainersHandler(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		service    *fakeContainerLister
		statusCode int
		body       string
		wantAll    bool
	}{
		{
			name:       "running containers by default",
			service:    &fakeContainerLister{containers: []domain.Container{}},
			statusCode: http.StatusOK,
			body:       "[]",
		},
		{
			name:       "include stopped containers",
			query:      "?all=true",
			service:    &fakeContainerLister{containers: []domain.Container{{ID: "id", Name: "name", Image: "image", State: "exited", Status: "Exited"}}},
			statusCode: http.StatusOK,
			body:       `[{"id":"id","name":"name","image":"image","state":"exited","status":"Exited"}]`,
			wantAll:    true,
		},
		{
			name:       "Docker unreachable",
			service:    &fakeContainerLister{err: errors.New("connection failed")},
			statusCode: http.StatusServiceUnavailable,
			body:       `{"error":"Docker is unreachable"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/containers"+tt.query, nil)
			router := gin.New()
			router.GET("/api/v1/containers", NewContainersHandler(tt.service))

			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.statusCode {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.statusCode)
			}
			if recorder.Body.String() != tt.body {
				t.Fatalf("body = %q, want %q", recorder.Body.String(), tt.body)
			}
			if tt.service.all != tt.wantAll {
				t.Fatalf("all = %t, want %t", tt.service.all, tt.wantAll)
			}
			if !tt.service.hasLimit {
				t.Fatal("service context has no deadline")
			}
			if remaining := time.Until(tt.service.deadline); remaining > 5*time.Second || remaining <= 0 {
				t.Fatalf("service deadline is not within 5 seconds: %s", remaining)
			}
		})
	}
}
