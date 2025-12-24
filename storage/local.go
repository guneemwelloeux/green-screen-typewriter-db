package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const indexFileName = ".index.json"

// Index represents the collection index
type Index struct {
	IDs []string `json:"ids"`
}

// LocalStorage handles file-based storage in a local data directory
type LocalStorage struct {
	dataDir string
	mu      sync.RWMutex // Protects index operations
}

// NewLocalStorage creates a new LocalStorage instance with the specified data directory
func NewLocalStorage(dataDir string) *LocalStorage {
	ls := &LocalStorage{
		dataDir: dataDir,
	}

	// Initialize index if it doesn't exist
	if err := ls.initializeIndex(); err != nil {
		// Log error but don't fail - we can rebuild from files if needed
		fmt.Printf("Warning: failed to initialize index: %v\n", err)
	}

	return ls
}

// initializeIndex creates the index file if it doesn't exist
func (ls *LocalStorage) initializeIndex() error {
	indexPath := filepath.Join(ls.dataDir, indexFileName)

	// Check if index exists
	if _, err := os.Stat(indexPath); err == nil {
		return nil // Index already exists
	}

	// Ensure data directory exists
	if err := os.MkdirAll(ls.dataDir, 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}

	// Check if there are existing files to index
	entries, err := os.ReadDir(ls.dataDir)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	// Build index from existing files
	var ids []string
	for _, entry := range entries {
		if !entry.IsDir() && entry.Name() != indexFileName {
			ids = append(ids, entry.Name())
		}
	}

	// Create initial index
	index := Index{IDs: ids}
	return ls.writeIndex(&index)
}

// readIndex reads the index file
func (ls *LocalStorage) readIndex() (*Index, error) {
	indexPath := filepath.Join(ls.dataDir, indexFileName)

	data, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &Index{IDs: []string{}}, nil
		}
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("failed to parse index: %w", err)
	}

	return &index, nil
}

// writeIndex writes the index file atomically
func (ls *LocalStorage) writeIndex(index *Index) error {
	indexPath := filepath.Join(ls.dataDir, indexFileName)
	tempPath := indexPath + ".tmp"

	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal index: %w", err)
	}

	// Write to temp file first
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp index: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, indexPath); err != nil {
		os.Remove(tempPath) // Clean up temp file
		return fmt.Errorf("failed to rename index: %w", err)
	}

	return nil
}

// addToIndex adds an ID to the index
func (ls *LocalStorage) addToIndex(id string) error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	index, err := ls.readIndex()
	if err != nil {
		return err
	}

	// Check if ID already exists
	for _, existingID := range index.IDs {
		if existingID == id {
			return nil // Already in index
		}
	}

	// Add new ID
	index.IDs = append(index.IDs, id)
	return ls.writeIndex(index)
}

// removeFromIndex removes an ID from the index
func (ls *LocalStorage) removeFromIndex(id string) error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	index, err := ls.readIndex()
	if err != nil {
		return err
	}

	// Filter out the ID
	newIDs := make([]string, 0, len(index.IDs))
	for _, existingID := range index.IDs {
		if existingID != id {
			newIDs = append(newIDs, existingID)
		}
	}

	index.IDs = newIDs
	return ls.writeIndex(index)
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

	// Update index
	if err := ls.addToIndex(id); err != nil {
		// Log error but don't fail the save operation
		fmt.Printf("Warning: failed to update index after save: %v\n", err)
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

	// Update index
	if err := ls.removeFromIndex(id); err != nil {
		// Log error but don't fail the delete operation
		fmt.Printf("Warning: failed to update index after delete: %v\n", err)
	}

	return nil
}

// List returns all file IDs from the index
func (ls *LocalStorage) List() ([]string, error) {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	index, err := ls.readIndex()
	if err != nil {
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	// Return a copy to avoid concurrent modification issues
	ids := make([]string, len(index.IDs))
	copy(ids, index.IDs)

	return ids, nil
}

// RebuildIndex rebuilds the index from files on disk
// Useful if the index gets corrupted or out of sync
func (ls *LocalStorage) RebuildIndex() error {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	// Check if directory exists
	if _, err := os.Stat(ls.dataDir); os.IsNotExist(err) {
		// Create empty index
		return ls.writeIndex(&Index{IDs: []string{}})
	}

	// Read directory contents
	entries, err := os.ReadDir(ls.dataDir)
	if err != nil {
		return fmt.Errorf("failed to read data directory: %w", err)
	}

	// Collect all file names (excluding directories and index file)
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && entry.Name() != indexFileName {
			ids = append(ids, entry.Name())
		}
	}

	// Write new index
	index := Index{IDs: ids}
	return ls.writeIndex(&index)
}
