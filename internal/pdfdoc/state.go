package pdfdoc

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const stateSchemaVersion = 2

// ReadingProgress records per-file reading state.
type ReadingProgress struct {
	Page      int       `json:"page"`
	Zoom      float64   `json:"zoom"`
	FitMode   FitMode   `json:"fitMode,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

// AppState is the persisted workspace state stored in ~/.pdf-previewer/state.json.
type AppState struct {
	Version    int                        `json:"version"`
	LastFolder string                     `json:"lastFolder,omitempty"`
	LastFile   string                     `json:"lastFile,omitempty"`
	DarkMode   *bool                      `json:"darkMode,omitempty"`
	Language   string                     `json:"language,omitempty"`
	Files      map[string]ReadingProgress `json:"files,omitempty"`
}

// StateStore reads and atomically writes AppState to disk.
type StateStore struct {
	mu   sync.Mutex
	path string
}

// DefaultStatePath returns ~/.pdf-previewer/state.json.
func DefaultStatePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("pdfdoc: resolve home dir: %w", err)
	}
	return filepath.Join(home, ".pdf-previewer", "state.json"), nil
}

// NewStateStore creates a store backed by the given JSON file path.
func NewStateStore(path string) *StateStore {
	return &StateStore{path: path}
}

// Path returns the backing file path.
func (s *StateStore) Path() string {
	return s.path
}

// Load reads AppState from disk. If the file does not exist, an empty initialized state is returned.
func (s *StateStore) Load() (AppState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *StateStore) loadLocked() (AppState, error) {
	empty := AppState{
		Version: stateSchemaVersion,
		Files:   make(map[string]ReadingProgress),
	}
	if s.path == "" {
		return empty, nil
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return empty, fmt.Errorf("pdfdoc: read state %q: %w", s.path, err)
	}
	var st AppState
	if err := json.Unmarshal(data, &st); err != nil {
		return empty, fmt.Errorf("pdfdoc: parse state %q: %w", s.path, err)
	}
	if st.Version == 0 {
		st.Version = stateSchemaVersion
	}
	if st.Files == nil {
		st.Files = make(map[string]ReadingProgress)
	}
	return st, nil
}

// Save atomically writes AppState to disk using a temporary file and rename.
func (s *StateStore) Save(st AppState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(st)
}

func (s *StateStore) saveLocked(st AppState) error {
	if s.path == "" {
		return nil
	}
	st.Version = stateSchemaVersion
	if st.Files == nil {
		st.Files = make(map[string]ReadingProgress)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("pdfdoc: create state dir %q: %w", dir, err)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("pdfdoc: encode state: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".state-*.tmp")
	if err != nil {
		return fmt.Errorf("pdfdoc: create temp state file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("pdfdoc: write temp state: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("pdfdoc: sync temp state: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("pdfdoc: close temp state: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("pdfdoc: rename state file: %w", err)
	}
	cleanup = false
	return nil
}

// Update atomically loads, mutates, and persists the AppState.
func (s *StateStore) Update(fn func(*AppState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.loadLocked()
	if err != nil {
		// Recover cleanly if a prior file was corrupted rather than permanently blocking saves.
		st = AppState{Version: stateSchemaVersion, Files: make(map[string]ReadingProgress)}
	}
	fn(&st)
	return s.saveLocked(st)
}
