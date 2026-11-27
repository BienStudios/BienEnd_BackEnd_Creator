package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseEnvExample(t *testing.T) {

	// Arrange: Create a temporary .env.example file for isolated testing
	tmpDir := t.TempDir()
	tmpFilePath := filepath.Join(tmpDir, ".env.example")

	content := `# Backend Settings (ignored comment line)

	# Server Port
	PORT=8080

	# Database Username
	DB_USER=user

	# Database User's Password
	DB_PASS="admin"
	`

	err := os.WriteFile(tmpFilePath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create temporary fixture file: %v", err)
	}

	// Act: Execute the parser
	config, err := ParseEnvExample(tmpFilePath)

	// Assert: Validate parsing execution and general structure
	if err != nil {
		t.Fatalf("expected error to be nil, got: %v", err)
	}

	if config == nil {
		t.Fatalf("expected a valid EnvConfig instance, got nil")
	}

	expectedVars := 3
	if len(config.Variables) != expectedVars {
		t.Errorf("expected %d variables in config, got %d", expectedVars, len(config.Variables))
	}

	// Validate PORT variable mapping and descriptions
	portVar, exists := config.Variables["PORT"]
	if !exists {
		t.Errorf("expected 'PORT' key to exist in configuration variables")
	} else {
		if portVar.Value != "8080" {
			t.Errorf("expected PORT value '8080', got '%s'", portVar.Value)
		}

		if portVar.Description != "Server Port" {
			t.Errorf("expected PORT description 'Server Port', got '%s", portVar.Description)
		}
	}

	// Simulate user interaction: Modifying a variable value dynamically (TUI/GUI mutation flow)
	dbUserVar, exists := config.Variables["DB_USER"]
	if exists {
		dbUserVar.Value = "test_user"
	} else {
		t.Errorf("expected 'DB_USER' key to exist for mutation test")
	}

	// Validate quote stripping on string values
	dbPassVar, exists := config.Variables["DB_PASS"]
	if exists && dbPassVar.Value != "admin" {
		t.Errorf("expected quotes to be stripped from DB_PASS, got: '%s'", dbPassVar.Value)
	}

	// Log parsed and mutated state for inspection (visible with 'go test -v')
	for _, key := range config.Order {
		v := config.Variables[key]

		t.Logf("Key: %-10s | Value: %-10s | Default: %-10s | Description %s", v.Key, v.Value, v.DefaultValue, v.Description)
	}
}
