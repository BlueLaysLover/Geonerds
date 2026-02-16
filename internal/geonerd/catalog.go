package geonerd

import (
	"errors"
	"math/rand"
	"strings"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)

// Country represents a canonical country entry for question generation.
type Country struct {
	// Code is the ISO country code used for answers and assets.
	Code string `json:"code"`
	// Name is the display name shown to players.
	Name string `json:"name"`
}

// CountryCatalog provides random access to countries for question generation.
type CountryCatalog struct {
	// Countries is the full list of available countries.
	Countries []Country
	// byCode provides quick lookup by country code.
	byCode map[string]Country
}

// NewCountryCatalogFromData converts the shared data.Countries list into
// a catalog suitable for GeoNerd.
func NewCountryCatalogFromData() *CountryCatalog {
	catalog := &CountryCatalog{
		Countries: make([]Country, 0, len(data.Countries)),
		byCode:    make(map[string]Country, len(data.Countries)),
	}

	for _, c := range data.Countries {
		country := Country{Code: c.Code, Name: c.Name}
		catalog.Countries = append(catalog.Countries, country)
		catalog.byCode[strings.ToUpper(c.Code)] = country
	}

	return catalog
}

// RandomCountry returns a random country using the provided RNG.
func (c *CountryCatalog) RandomCountry(rng *rand.Rand) (Country, error) {
	if len(c.Countries) == 0 {
		return Country{}, errors.New("country catalog is empty")
	}
	return c.Countries[rng.Intn(len(c.Countries))], nil
}

// RandomCountries returns N distinct countries using the provided RNG.
func (c *CountryCatalog) RandomCountries(rng *rand.Rand, count int) ([]Country, error) {
	if count <= 0 {
		return nil, errors.New("count must be positive")
	}
	if len(c.Countries) < count {
		return nil, errors.New("not enough countries for requested count")
	}

	selected := make([]Country, 0, count)
	used := make(map[string]bool, count)

	for len(selected) < count {
		country := c.Countries[rng.Intn(len(c.Countries))]
		if used[country.Code] {
			continue
		}
		used[country.Code] = true
		selected = append(selected, country)
	}

	return selected, nil
}

// CapitalCatalog stores mappings from country code to capital name.
type CapitalCatalog struct {
	// Capitals maps country code to capital name.
	Capitals map[string]string
}

// NewCapitalCatalog returns a minimal built-in set of capitals.
//
// Production deployments should expand this map or load it from a trusted dataset.
func NewCapitalCatalog() *CapitalCatalog {
	return &CapitalCatalog{
		Capitals: map[string]string{
			"US": "Washington, D.C.",
			"IN": "New Delhi",
			"FR": "Paris",
			"JP": "Tokyo",
			"BR": "Brasilia",
			"ZA": "Pretoria",
			"AU": "Canberra",
			"NG": "Abuja",
			"CA": "Ottawa",
			"DE": "Berlin",
		},
	}
}

// RandomCapital returns a random (country, capital) pair.
func (c *CapitalCatalog) RandomCapital(rng *rand.Rand) (Country, string, error) {
	if len(c.Capitals) == 0 {
		return Country{}, "", errors.New("capital catalog is empty")
	}

	// Convert map keys to a slice for deterministic random access.
	keys := make([]string, 0, len(c.Capitals))
	for code := range c.Capitals {
		keys = append(keys, code)
	}

	code := keys[rng.Intn(len(keys))]
	capital := c.Capitals[code]

	// Fallback to data catalog for country details.
	country := Country{Code: code, Name: code}
	for _, ctry := range data.Countries {
		if strings.EqualFold(ctry.Code, code) {
			country = Country{Code: ctry.Code, Name: ctry.Name}
			break
		}
	}

	return country, capital, nil
}

// MapRegion describes a selectable region for map-based questions.
type MapRegion struct {
	// ID uniquely identifies the region entry.
	ID string
	// CountryCode is the correct answer.
	CountryCode string
	// GeoJSON is the polygon payload used by clients to render the region.
	GeoJSON string
}

// MapRegionCatalog provides a dataset for map-region questions.
type MapRegionCatalog struct {
	// Regions contains all known regions.
	Regions []MapRegion
}

// NewMapRegionCatalog returns a minimal built-in map region dataset.
//
// Production deployments should load this from a GIS asset pipeline.
func NewMapRegionCatalog() *MapRegionCatalog {
	return &MapRegionCatalog{
		Regions: []MapRegion{
			{
				ID:          "region-fr",
				CountryCode: "FR",
				GeoJSON:     "{\"type\":\"Polygon\",\"coordinates\":[[[2.0,49.0],[2.5,43.0],[7.0,43.5],[7.0,49.0],[2.0,49.0]]]}",
			},
			{
				ID:          "region-in",
				CountryCode: "IN",
				GeoJSON:     "{\"type\":\"Polygon\",\"coordinates\":[[[68.0,36.0],[68.0,8.0],[97.0,8.0],[97.0,36.0],[68.0,36.0]]]}",
			},
			{
				ID:          "region-br",
				CountryCode: "BR",
				GeoJSON:     "{\"type\":\"Polygon\",\"coordinates\":[[[-74.0,5.0],[-74.0,-33.0],[-34.0,-33.0],[-34.0,5.0],[-74.0,5.0]]]}",
			},
		},
	}
}

// RandomRegion returns a random region from the catalog.
func (c *MapRegionCatalog) RandomRegion(rng *rand.Rand) (MapRegion, error) {
	if len(c.Regions) == 0 {
		return MapRegion{}, errors.New("map region catalog is empty")
	}
	return c.Regions[rng.Intn(len(c.Regions))], nil
}

// NewRNG returns a seeded RNG for question generation.
//
// The RNG uses the current time, which is good for production randomness
// while still being deterministic within a single request lifecycle.
func NewRNG() *rand.Rand {
	return rand.New(rand.NewSource(time.Now().UnixNano()))
}
