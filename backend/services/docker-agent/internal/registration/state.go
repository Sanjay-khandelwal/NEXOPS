package registration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const credentialsFileName = "credentials.json"

func LoadOrEnroll(
	ctx context.Context,
	managerURL, enrollmentTokenFile, stateDirectory, version string,
) (*Client, *Credentials, error) {
	if strings.TrimSpace(managerURL) == "" {
		return nil, nil, nil
	}
	manager, err := NewClient(managerURL)
	if err != nil {
		return nil, nil, err
	}

	credentialsPath := filepath.Join(stateDirectory, credentialsFileName)
	credentials, err := readCredentials(credentialsPath)
	if err == nil {
		return manager, &credentials, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("read saved agent credentials: %w", err)
	}

	tokenBytes, err := os.ReadFile(enrollmentTokenFile)
	if err != nil {
		return nil, nil, fmt.Errorf("read agent enrollment token file: %w", err)
	}
	token := strings.TrimSpace(string(tokenBytes))
	if token == "" {
		return nil, nil, fmt.Errorf("agent enrollment token file is empty")
	}
	credentials, err = manager.Enroll(ctx, token, version)
	if err != nil {
		return nil, nil, err
	}
	if err := writeCredentials(credentialsPath, credentials); err != nil {
		return nil, nil, err
	}
	return manager, &credentials, nil
}

func readCredentials(path string) (Credentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Credentials{}, err
	}
	var credentials Credentials
	if err := json.Unmarshal(data, &credentials); err != nil {
		return Credentials{}, fmt.Errorf("decode saved credentials: %w", err)
	}
	if credentials.AgentID == "" || credentials.Credential == "" {
		return Credentials{}, fmt.Errorf("saved agent credentials are incomplete")
	}
	return credentials, nil
}

func writeCredentials(path string, credentials Credentials) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("create agent state directory: %w", err)
	}
	data, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("encode agent credentials: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("persist agent credentials: %w", err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		return fmt.Errorf("secure agent credential file: %w", err)
	}
	return nil
}
