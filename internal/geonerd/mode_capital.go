package geonerd

import (
	"context"
	"encoding/json"
	"math/rand"
	"strings"
	"time"
)

// CapitalMode asks players to identify the capital of a country.
type CapitalMode struct {
	// Countries provides country data for question generation.
	Countries *CountryCatalog
	// Capitals provides the country -> capital mapping.
	Capitals *CapitalCatalog
	// RNG provides randomness for question generation.
	RNG *rand.Rand
}

// ID returns the mode ID.
func (m *CapitalMode) ID() string {
	return "capital"
}

// Name returns the display name.
func (m *CapitalMode) Name() string {
	return "Identify Capital"
}

// Generate creates a capital question.
func (m *CapitalMode) Generate(ctx context.Context, difficulty float64) (Question, error) {
	_ = ctx
	if m.RNG == nil {
		m.RNG = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	country, capital, err := m.Capitals.RandomCapital(m.RNG)
	if err != nil {
		return Question{}, err
	}

	// Create distractor capitals.
	distractors := make([]string, 0, 3)
	used := map[string]bool{strings.ToLower(capital): true}
	for len(distractors) < 3 {
		_, candidate, err := m.Capitals.RandomCapital(m.RNG)
		if err != nil {
			return Question{}, err
		}
		key := strings.ToLower(candidate)
		if used[key] {
			continue
		}
		used[key] = true
		distractors = append(distractors, candidate)
	}

	options := append([]string{capital}, distractors...)
	m.RNG.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	payload := map[string]interface{}{
		"country": map[string]string{
			"code": country.Code,
			"name": country.Name,
		},
		"options": options,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Question{}, err
	}

	nowMs := time.Now().UnixMilli()

	return Question{
		ID:            "capital-" + country.Code + "-" + strings.ReplaceAll(strings.ToLower(country.Name), " ", "-"),
		ModeID:        m.ID(),
		Payload:       payloadJSON,
		AnswerKey:     strings.ToLower(strings.TrimSpace(capital)),
		Difficulty:    difficulty,
		TimeLimitMs:   m.TimeLimitMs(difficulty),
		GeneratedAtMs: nowMs,
	}, nil
}

// Validate checks whether the answer matches the correct capital.
func (m *CapitalMode) Validate(question Question, answer string) (bool, string) {
	normalized := strings.ToLower(strings.TrimSpace(answer))
	return normalized == question.AnswerKey, normalized
}

// TimeLimitMs returns a time limit based on difficulty.
func (m *CapitalMode) TimeLimitMs(difficulty float64) int64 {
	return int64(10000 + (difficulty-1.0)*1000)
}

// ScoreWeight returns the scoring multiplier for this mode.
func (m *CapitalMode) ScoreWeight(difficulty float64) float64 {
	return 1.1 + (difficulty-1.0)*0.05
}

// PayloadSchema documents the payload shape sent to the client.
func (m *CapitalMode) PayloadSchema() string {
	return "{ country: { code: string, name: string }, options: [string] }"
}
