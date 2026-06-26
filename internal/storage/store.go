// Package storage persists scan results to disk. v0.1 uses plain JSON
// files for simplicity — this gets swapped for SQLite in a later
// milestone once the pipeline (recon -> vuln scan -> report) is stable.
package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"offsec-fw/internal/models"
)

// Save writes a ScanResult to disk as indented JSON.
func Save(result *models.ScanResult, path string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal scan result: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write scan result to %s: %w", path, err)
	}
	return nil
}

// Load reads a previously saved ScanResult back from disk.
func Load(path string) (*models.ScanResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read scan result from %s: %w", path, err)
	}
	var result models.ScanResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse scan result from %s: %w", path, err)
	}
	return &result, nil
}
