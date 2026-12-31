package registration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
)

func TestLoadOrEnrollPersistsAndReusesCredentials(t *testing.T) {
	var enrollments atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != enrollmentPath {
			t.Fatalf("enrollment request = %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Token   string `json:"token"`
			Runtime string `json:"runtime"`
			Version string `json:"version"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Token != "one-time" || request.Runtime != "docker" || request.Version != "v1" {
			t.Fatalf("enrollment request = %+v", request)
		}
		enrollments.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"agent":{"id":"agent-1"},"credential":"agent-secret"}`))
	}))
	defer server.Close()

	tempDir := t.TempDir()
	tokenPath := filepath.Join(tempDir, "token")
	if err := os.WriteFile(tokenPath, []byte("one-time\n"), 0600); err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(tempDir, "state")

	manager, credentials, err := LoadOrEnroll(context.Background(), server.URL, tokenPath, stateDir, "v1")
	if err != nil {
		t.Fatal(err)
	}
	if manager == nil || credentials.AgentID != "agent-1" || credentials.Credential != "agent-secret" {
		t.Fatalf("credentials = %+v", credentials)
	}
	if enrollments.Load() != 1 {
		t.Fatalf("enrollments = %d, want 1", enrollments.Load())
	}

	_, saved, err := LoadOrEnroll(
		context.Background(),
		server.URL,
		filepath.Join(tempDir, "missing-token"),
		stateDir,
		"v1",
	)
	if err != nil {
		t.Fatal(err)
	}
	if saved.AgentID != credentials.AgentID || saved.Credential != credentials.Credential {
		t.Fatalf("saved credentials = %+v, want %+v", saved, credentials)
	}
	if enrollments.Load() != 1 {
		t.Fatalf("enrollments after reload = %d, want 1", enrollments.Load())
	}
}

func TestLoadOrEnrollAllowsLocalOnlyMode(t *testing.T) {
	manager, credentials, err := LoadOrEnroll(context.Background(), "", "", "", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if manager != nil || credentials != nil {
		t.Fatalf("local-only registration = (%v, %v), want (nil, nil)", manager, credentials)
	}
}

func TestHeartbeatSendsCredentialAndRuntimeHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != heartbeatPath {
			t.Fatalf("heartbeat request = %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer agent-secret" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-Agent-Version") != "v1" || r.Header.Get("X-Agent-Runtime-Status") != "unreachable" {
			t.Fatalf("heartbeat headers = %#v", r.Header)
		}
		var payload struct {
			Containers []domain.Container     `json:"containers"`
			Event      *domain.ContainerEvent `json:"event"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Containers) != 1 ||
			payload.Containers[0].ID != "container-1" ||
			payload.Containers[0].Name != "web" {
			t.Fatalf("heartbeat inventory = %+v", payload.Containers)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	manager, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	containers := []domain.Container{{ID: "container-1", Name: "web", Image: "nginx:latest", State: "running", Status: "Up 3 minutes"}}
	if err := manager.Heartbeat(
		context.Background(),
		Credentials{AgentID: "agent-1", Credential: "agent-secret"},
		"v1",
		"unreachable",
		&containers,
		nil,
	); err != nil {
		t.Fatal(err)
	}
}

func TestHeartbeatSendsContainerEvent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Event *domain.ContainerEvent `json:"event"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Event == nil ||
			payload.Event.Action != "stop" ||
			payload.Event.ContainerID != "container-1" {
			t.Fatalf("heartbeat event = %+v", payload.Event)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	manager, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	event := &domain.ContainerEvent{
		Action:      "stop",
		ContainerID: "container-1",
		OccurredAt:  time.Date(2026, time.December, 31, 6, 0, 0, 0, time.UTC),
	}
	if err := manager.Heartbeat(
		context.Background(),
		Credentials{AgentID: "agent-1", Credential: "agent-secret"},
		"v1",
		"connected",
		nil,
		event,
	); err != nil {
		t.Fatal(err)
	}
}

func TestContainerCommandPollingAndResultReporting(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer agent-secret" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == commandsPath:
			_, _ = w.Write([]byte(`{"id":"command-1","container_id":"container-1","action":"restart"}`))
		case r.Method == http.MethodPost && r.URL.Path == commandsPath+"/command-1/result":
			var result domain.ContainerCommandResult
			if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
			if !result.Success {
				t.Fatalf("command result = %+v", result)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected command request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	manager, err := NewClient(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	credentials := Credentials{AgentID: "agent-1", Credential: "agent-secret"}
	command, err := manager.PollContainerCommand(context.Background(), credentials)
	if err != nil {
		t.Fatal(err)
	}
	if command == nil || command.ID != "command-1" || command.Action != "restart" {
		t.Fatalf("polled command = %+v", command)
	}
	if err := manager.CompleteContainerCommand(
		context.Background(),
		credentials,
		command.ID,
		domain.ContainerCommandResult{Success: true},
	); err != nil {
		t.Fatal(err)
	}
}
