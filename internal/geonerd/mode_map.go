package geonerd

import (
	"context"
	"encoding/json"
	"math/rand"
	"strings"
	"time"
)

// MapMode asks players to identify a country by a highlighted map region.
type MapMode struct {
	// Countries provides country data for options.
	Countries *CountryCatalog
	// Regions provides GeoJSON regions for question generation.
	Regions *MapRegionCatalog
	// RNG provides randomness for question generation.
	RNG *rand.Rand
}

// ID returns the mode ID.
func (m *MapMode) ID() string {
	return "map"
}

// Name returns the display name.
func (m *MapMode) Name() string {
	return "Identify Country by Map Region"
}

// Generate creates a map region question.
func (m *MapMode) Generate(ctx context.Context, difficulty float64) (Question, error) {
	_ = ctx
	if m.RNG == nil {
		m.RNG = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	region, err := m.Regions.RandomRegion(m.RNG)
	if err != nil {
		return Question{}, err
	}

	// Create options with the correct country plus distractors.
	correct := Country{Code: region.CountryCode, Name: region.CountryCode}
	for _, c := range m.Countries.Countries {
		if strings.EqualFold(c.Code, region.CountryCode) {
			correct = c
			break
		}
	}

	options := make([]Country, 0, 4)
	options = append(options, correct)

	used := map[string]bool{correct.Code: true}
	for len(options) < 4 {
		candidate, err := m.Countries.RandomCountry(m.RNG)
		if err != nil {
			return Question{}, err
		}
		if used[candidate.Code] {
			continue
		}
		used[candidate.Code] = true
		options = append(options, candidate)
	}
	m.RNG.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	payload := map[string]interface{}{
		"region_id":     region.ID,
		"region_geojson": region.GeoJSON,
		"options":       options,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Question{}, err
	}

	nowMs := time.Now().UnixMilli()

	return Question{
		ID:            "map-" + region.ID,
		ModeID:        m.ID(),
		Payload:       payloadJSON,
		AnswerKey:     strings.ToLower(correct.Code),
		Difficulty:    difficulty,
		TimeLimitMs:   m.TimeLimitMs(difficulty),
		GeneratedAtMs: nowMs,
	}, nil
}

// Validate checks whether the answer matches the correct country code.
func (m *MapMode) Validate(question Question, answer string) (bool, string) {
	normalized := strings.ToLower(strings.TrimSpace(answer))
	return normalized == question.AnswerKey, normalized
}

// TimeLimitMs returns a time limit based on difficulty.
func (m *MapMode) TimeLimitMs(difficulty float64) int64 {
	return int64(12000 + (difficulty-1.0)*1000)
}

// ScoreWeight returns the scoring multiplier for this mode.
func (m *MapMode) ScoreWeight(difficulty float64) float64 {
	return 1.3 + (difficulty-1.0)*0.05
}

// PayloadSchema documents the payload shape sent to the client.
func (m *MapMode) PayloadSchema() string {
	return "{ region_id: string, region_geojson: string, options: [{ code: string, name: string }] }"
}
