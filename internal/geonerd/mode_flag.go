package geonerd

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// FlagMode asks players to identify the country from a flag image.
type FlagMode struct {
	// Catalog provides country data for question generation.
	Catalog *CountryCatalog
	// RNG provides randomness for question generation.
	RNG *rand.Rand
}

// ID returns the mode ID.
func (m *FlagMode) ID() string {
	return "flag"
}

// Name returns the display name.
func (m *FlagMode) Name() string {
	return "Identify Country by Flag"
}

// Generate creates a new flag question.
func (m *FlagMode) Generate(ctx context.Context, difficulty float64) (Question, error) {
	_ = ctx
	if m.RNG == nil {
		m.RNG = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	// Pick one correct country and three incorrect options.
	correct, err := m.Catalog.RandomCountry(m.RNG)
	if err != nil {
		return Question{}, err
	}

	options := make([]Country, 0, 4)
	options = append(options, correct)

	used := map[string]bool{correct.Code: true}
	for len(options) < 4 {
		candidate, err := m.Catalog.RandomCountry(m.RNG)
		if err != nil {
			return Question{}, err
		}
		if used[candidate.Code] {
			continue
		}
		used[candidate.Code] = true
		options = append(options, candidate)
	}

	// Shuffle options to avoid always showing the correct answer first.
	m.RNG.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	payload := map[string]interface{}{
		"flag_image_url": fmt.Sprintf("https://flagcdn.com/w320/%s.png", strings.ToLower(correct.Code)),
		"options":        options,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Question{}, err
	}

	nowMs := time.Now().UnixMilli()

	return Question{
		ID:            fmt.Sprintf("flag-%d", nowMs),
		ModeID:        m.ID(),
		Payload:       payloadJSON,
		AnswerKey:     strings.ToLower(correct.Code),
		Difficulty:    difficulty,
		TimeLimitMs:   m.TimeLimitMs(difficulty),
		GeneratedAtMs: nowMs,
	}, nil
}

// Validate checks whether the answer matches the correct country code.
func (m *FlagMode) Validate(question Question, answer string) (bool, string) {
	normalized := strings.ToLower(strings.TrimSpace(answer))
	return normalized == question.AnswerKey, normalized
}

// TimeLimitMs returns a time limit that scales slightly with difficulty.
func (m *FlagMode) TimeLimitMs(difficulty float64) int64 {
	return int64(11000 + (difficulty-1.0)*1000)
}

// ScoreWeight returns the scoring multiplier for this mode.
func (m *FlagMode) ScoreWeight(difficulty float64) float64 {
	return 1.0 + (difficulty-1.0)*0.05
}

// PayloadSchema documents the payload shape sent to the client.
func (m *FlagMode) PayloadSchema() string {
	return "{ flag_image_url: string, options: [{ code: string, name: string }] }"
}
