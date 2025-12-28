// Package state provides instance metadata persistence.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/jetpack-io/jetpack/internal/domain/instance"
)

// ErrInstanceNotFound is returned when an instance is not found.
var ErrInstanceNotFound = errors.New("instance not found")

// Store persists instance metadata to disk.
type Store struct {
	stateDir string
	mu       sync.RWMutex
	instances map[instance.InstanceID]*instance.Instance
}

// NewStore creates a new state store.
func NewStore(stateDir string) (*Store, error) {
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		return nil, fmt.Errorf("create state directory: %w", err)
	}

	store := &Store{
		stateDir:  stateDir,
		instances: make(map[instance.InstanceID]*instance.Instance),
	}

	// Load existing instances
	if err := store.loadAll(); err != nil {
		return nil, fmt.Errorf("load instances: %w", err)
	}

	return store, nil
}

// Save persists an instance to disk.
func (s *Store) Save(inst *instance.Instance) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(inst, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal instance: %w", err)
	}

	path := filepath.Join(s.stateDir, string(inst.ID)+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write state file: %w", err)
	}

	s.instances[inst.ID] = inst
	return nil
}

// Get retrieves an instance by ID.
func (s *Store) Get(id instance.InstanceID) (*instance.Instance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	inst, exists := s.instances[id]
	if !exists {
		return nil, ErrInstanceNotFound
	}

	return inst, nil
}

// List returns all instances.
func (s *Store) List() []*instance.Instance {
	s.mu.RLock()
	defer s.mu.RUnlock()

	instances := make([]*instance.Instance, 0, len(s.instances))
	for _, inst := range s.instances {
		instances = append(instances, inst)
	}

	return instances
}

// Delete removes an instance from the store.
func (s *Store) Delete(id instance.InstanceID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.stateDir, string(id)+".json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove state file: %w", err)
	}

	delete(s.instances, id)
	return nil
}

// loadAll loads all instances from disk.
func (s *Store) loadAll() error {
	entries, err := os.ReadDir(s.stateDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No instances yet
		}
		return fmt.Errorf("read state directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(s.stateDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			// Log warning but continue
			continue
		}

		var inst instance.Instance
		if err := json.Unmarshal(data, &inst); err != nil {
			// Log warning but continue
			continue
		}

		s.instances[inst.ID] = &inst
	}

	return nil
}


