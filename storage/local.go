package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// LocalStorage handles file-based storage in a local data directory
type LocalStorage struct {
	dataDir string
}

// NewLocalStorage creates a new LocalStorage instance with the specified data directory
func NewLocalStorage(dataDir string) *LocalStorage {
	return &LocalStorage{
		dataDir: dataDir,
	}
}

// Save writes content to a file with the given ID in the data directory
func (ls *LocalStorage) Save(id string, content []byte) error {
	// Ensure the data directory exists
	if err := os.MkdirAll(ls.dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Create the file path
	filePath := filepath.Join(ls.dataDir, id)

	// Write the content to the file
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", id, err)
	}

	return nil
}

// Read retrieves content from a file with the given ID
func (ls *LocalStorage) Read(id string) ([]byte, error) {
	filePath := filepath.Join(ls.dataDir, id)

	// Read the file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file %s not found", id)
		}
		return nil, fmt.Errorf("failed to read file %s: %w", id, err)
	}

	return content, nil
}

// Delete removes a file with the given ID from the data directory
func (ls *LocalStorage) Delete(id string) error {
	filePath := filepath.Join(ls.dataDir, id)

	// Remove the file
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file %s not found", id)
		}
		return fmt.Errorf("failed to delete file %s: %w", id, err)
	}

	return nil
}

// List returns all file IDs (filenames) in the data directory
func (ls *LocalStorage) List() ([]string, error) {
	// Check if directory exists
	if _, err := os.Stat(ls.dataDir); os.IsNotExist(err) {
		// Return empty list if directory doesn't exist yet
		return []string{}, nil
	}

	// Read directory contents
	entries, err := os.ReadDir(ls.dataDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read data directory: %w", err)
	}

	// Collect all file names (excluding directories)
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			ids = append(ids, entry.Name())
		}
	}

	return ids, nil
}
