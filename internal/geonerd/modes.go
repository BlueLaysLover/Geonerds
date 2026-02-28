package geonerd

import (
	"context"
	"errors"
	"sync"
)

// Mode defines the behavior required for a GeoNerd game mode.
//
// Each mode is responsible for generating questions, validating answers,
// and defining its scoring weight and time limit.
type Mode interface {
	// ID is the unique mode identifier (flag, capital, map).
	ID() string
	// Name is a human-readable display name.
	Name() string
	// Generate produces a new question for the given difficulty.
	Generate(ctx context.Context, difficulty float64) (Question, error)
	// Validate checks whether the answer is correct and returns a normalized answer.
	Validate(question Question, answer string) (bool, string)
	// TimeLimitMs returns the time limit for the given difficulty.
	TimeLimitMs(difficulty float64) int64
	// ScoreWeight returns the per-mode scoring multiplier.
	ScoreWeight(difficulty float64) float64
	// PayloadSchema documents the payload JSON fields for clients.
	PayloadSchema() string
}

// ModeRegistry stores all registered modes and ensures safe concurrent access.
type ModeRegistry struct {
	mu    sync.RWMutex
	modes map[string]Mode
}

// NewModeRegistry creates an empty registry.
func NewModeRegistry() *ModeRegistry {
	return &ModeRegistry{
		modes: make(map[string]Mode),
	}
}

// Register adds a mode to the registry.
func (r *ModeRegistry) Register(mode Mode) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.modes[mode.ID()] = mode
}

// Get returns a mode by ID or nil if it does not exist.
func (r *ModeRegistry) Get(modeID string) Mode {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.modes[modeID]
}

// MustGet returns a mode or an error if it does not exist.
func (r *ModeRegistry) MustGet(modeID string) (Mode, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	mode, ok := r.modes[modeID]
	if !ok {
		return nil, errors.New("mode not registered")
	}

	return mode, nil
}

// AllIDs returns a slice of all registered mode IDs.
func (r *ModeRegistry) AllIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.modes))
	for id := range r.modes {
		ids = append(ids, id)
	}
	return ids
}

// All returns all registered modes.
func (r *ModeRegistry) All() []Mode {
	r.mu.RLock()
	defer r.mu.RUnlock()

	modes := make([]Mode, 0, len(r.modes))
	for _, m := range r.modes {
		modes = append(modes, m)
	}
	return modes
}
