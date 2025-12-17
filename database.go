package main

import (
	"fmt"
	pb "twgo/proto"

	"google.golang.org/protobuf/proto"
)

// Storage defines the interface for storage backends
type Storage interface {
	Save(id string, content []byte) error
	Read(id string) ([]byte, error)
	Delete(id string) error
	List() ([]string, error)
}

// Database manages Typewriter records using a storage backend
type Database struct {
	storage Storage

	// Cache for List operation
	listCache      []*Typewriter
	listCacheValid bool
}

// NewDatabase creates a new Database instance with the given storage backend
func NewDatabase(storage Storage) *Database {
	return &Database{
		storage:        storage,
		listCacheValid: false,
	}
}

// invalidateCache marks the list cache as invalid
func (db *Database) invalidateCache() {
	db.listCacheValid = false
	db.listCache = nil
}

// Create saves a new Typewriter record to the database
func (db *Database) Create(tw *Typewriter) error {
	if tw.ID == "" {
		return fmt.Errorf("typewriter ID cannot be empty")
	}

	// TODO: Encode with protobuf once schema is defined
	// For now, this is a placeholder for protobuf encoding
	data, err := encodeTypewriter(tw)
	if err != nil {
		return fmt.Errorf("failed to encode typewriter: %w", err)
	}

	if err := db.storage.Save(tw.ID, data); err != nil {
		return fmt.Errorf("failed to save typewriter: %w", err)
	}

	// Invalidate cache after creating a record
	db.invalidateCache()

	return nil
}

// Update modifies an existing Typewriter record in the database
func (db *Database) Update(tw *Typewriter) error {
	if tw.ID == "" {
		return fmt.Errorf("typewriter ID cannot be empty")
	}

	// TODO: Encode with protobuf once schema is defined
	// For now, this is a placeholder for protobuf encoding
	data, err := encodeTypewriter(tw)
	if err != nil {
		return fmt.Errorf("failed to encode typewriter: %w", err)
	}

	if err := db.storage.Save(tw.ID, data); err != nil {
		return fmt.Errorf("failed to update typewriter: %w", err)
	}

	// Invalidate cache after updating a record
	db.invalidateCache()

	return nil
}

// Retrieve fetches a Typewriter record by ID from the database
func (db *Database) Retrieve(id string) (*Typewriter, error) {
	if id == "" {
		return nil, fmt.Errorf("typewriter ID cannot be empty")
	}

	data, err := db.storage.Read(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read typewriter: %w", err)
	}

	// TODO: Decode with protobuf once schema is defined
	// For now, this is a placeholder for protobuf decoding
	tw, err := decodeTypewriter(data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode typewriter: %w", err)
	}

	return tw, nil
}

// Delete removes a Typewriter record from the database
func (db *Database) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("typewriter ID cannot be empty")
	}

	if err := db.storage.Delete(id); err != nil {
		return fmt.Errorf("failed to delete typewriter: %w", err)
	}

	// Invalidate cache after deleting a record
	db.invalidateCache()

	return nil
}

// List retrieves all Typewriter records from the database
// Results are cached until a Create, Update, or Delete operation occurs
func (db *Database) List() ([]*Typewriter, error) {
	// Return cached results if available
	if db.listCacheValid {
		return db.listCache, nil
	}

	// Get list of all IDs from storage
	ids, err := db.storage.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list typewriters: %w", err)
	}

	// Retrieve and decode each typewriter
	typewriters := make([]*Typewriter, 0, len(ids))
	for _, id := range ids {
		tw, err := db.Retrieve(id)
		if err != nil {
			// Log error but continue with other records
			fmt.Printf("Warning: failed to retrieve typewriter %s: %v\n", id, err)
			continue
		}
		typewriters = append(typewriters, tw)
	}

	// Cache the results
	db.listCache = typewriters
	db.listCacheValid = true

	return typewriters, nil
}

// encodeTypewriter encodes a Typewriter struct to bytes
// TODO: Replace with protobuf encoding once schema is defined
func encodeTypewriter(tw *Typewriter) ([]byte, error) {
	pb := &pb.Typewriter{
		Id:           tw.ID,
		Manufacturer: tw.Manufacturer,
		Model:        tw.Model,
		Year:         int32(tw.Year),
		Condition:    tw.Condition,
		Serial:       tw.Serial,
	}
	return proto.Marshal(pb)
}

// decodeTypewriter decodes bytes to a Typewriter struct
// TODO: Replace with protobuf decoding once schema is defined
func decodeTypewriter(data []byte) (*Typewriter, error) {
	pb := &pb.Typewriter{}
	if err := proto.Unmarshal(data, pb); err != nil {
		return nil, fmt.Errorf("failed to unmarshal typewriter: %w", err)
	}
	return &Typewriter{
		ID:           pb.Id,
		Manufacturer: pb.Manufacturer,
		Model:        pb.Model,
		Year:         int(pb.Year),
		Condition:    pb.Condition,
		Serial:       pb.Serial,
	}, nil
}
