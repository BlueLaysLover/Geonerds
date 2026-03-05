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

// MappableCountryCodes is the curated set of ~100 countries that render
// clearly and recognizably on the Natural Earth 110m world atlas TopoJSON.
// Tiny island nations, microstates, and countries that don't appear at 110m
// resolution are excluded.
var MappableCountryCodes = map[string]bool{
	// Europe
	"FR": true, "DE": true, "GB": true, "IT": true, "ES": true, "PL": true,
	"SE": true, "NO": true, "FI": true, "UA": true, "RO": true, "GR": true,
	"PT": true, "NL": true, "BE": true, "CH": true, "AT": true, "CZ": true,
	"HU": true, "RS": true, "BG": true, "SK": true, "HR": true, "BA": true,
	"AL": true, "IE": true, "DK": true, "LT": true, "LV": true, "EE": true,
	"SI": true, "MK": true, "ME": true, "BY": true, "MD": true, "IS": true,
	"XK": true,
	// Asia
	"RU": true, "CN": true, "IN": true, "JP": true, "KR": true, "KP": true,
	"ID": true, "TH": true, "VN": true, "MY": true, "PH": true, "MM": true,
	"KH": true, "LA": true, "BD": true, "NP": true, "LK": true, "PK": true,
	"AF": true, "IR": true, "IQ": true, "SA": true, "TR": true, "SY": true,
	"JO": true, "IL": true, "AE": true, "OM": true, "YE": true, "KZ": true,
	"UZ": true, "TM": true, "KG": true, "TJ": true, "MN": true, "AZ": true,
	"GE": true, "AM": true, "KW": true, "QA": true, "TW": true,
	// Africa
	"EG": true, "NG": true, "ZA": true, "KE": true, "ET": true, "DZ": true,
	"MA": true, "GH": true, "TZ": true, "SD": true, "SS": true, "LY": true,
	"TN": true, "CM": true, "CI": true, "SN": true, "ML": true, "NE": true,
	"TD": true, "AO": true, "MZ": true, "MG": true, "ZM": true, "ZW": true,
	"BW": true, "NA": true, "CG": true, "CD": true, "UG": true, "RW": true,
	"SO": true, "ER": true, "CF": true, "GA": true, "GN": true, "SL": true,
	"LR": true, "BF": true, "BJ": true, "TG": true, "MW": true, "BI": true,
	"LS": true, "SZ": true, "MR": true, "GW": true, "DJ": true, "GQ": true,
	// Americas
	"US": true, "CA": true, "MX": true, "BR": true, "AR": true, "CO": true,
	"PE": true, "CL": true, "VE": true, "EC": true, "BO": true, "PY": true,
	"UY": true, "GY": true, "SR": true, "CU": true, "HT": true, "DO": true,
	"GT": true, "HN": true, "NI": true, "CR": true, "PA": true, "SV": true,
	"BZ": true, "JM": true,
	// Oceania
	"AU": true, "NZ": true, "PG": true,
}

// NewMapCatalog returns a CountryCatalog containing only countries that
// render well on the 110m world map — suitable for the map highlight mode.
func NewMapCatalog() *CountryCatalog {
	catalog := &CountryCatalog{
		Countries: make([]Country, 0, len(MappableCountryCodes)),
		byCode:    make(map[string]Country, len(MappableCountryCodes)),
	}
	for _, c := range data.Countries {
		if MappableCountryCodes[strings.ToUpper(c.Code)] {
			country := Country{Code: c.Code, Name: c.Name}
			catalog.Countries = append(catalog.Countries, country)
			catalog.byCode[strings.ToUpper(c.Code)] = country
		}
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
			"US": "Washington, D.C.", "IN": "New Delhi", "FR": "Paris", "JP": "Tokyo",
			"BR": "Brasília", "ZA": "Pretoria", "AU": "Canberra", "NG": "Abuja",
			"CA": "Ottawa", "DE": "Berlin", "GB": "London", "IT": "Rome",
			"ES": "Madrid", "MX": "Mexico City", "AR": "Buenos Aires", "CO": "Bogotá",
			"PE": "Lima", "CL": "Santiago", "CN": "Beijing", "KR": "Seoul",
			"ID": "Jakarta", "TH": "Bangkok", "PK": "Islamabad", "SA": "Riyadh",
			"TR": "Ankara", "IR": "Tehran", "EG": "Cairo", "KE": "Nairobi",
			"ET": "Addis Ababa", "DZ": "Algiers", "MA": "Rabat", "GH": "Accra",
			"TZ": "Dodoma", "NZ": "Wellington", "SE": "Stockholm", "NO": "Oslo",
			"FI": "Helsinki", "PL": "Warsaw", "UA": "Kyiv", "RO": "Bucharest",
			"GR": "Athens", "PT": "Lisbon", "NL": "Amsterdam", "BE": "Brussels",
			"CH": "Bern", "AT": "Vienna", "RU": "Moscow", "PH": "Manila",
			"VN": "Hanoi", "MY": "Kuala Lumpur", "SG": "Singapore", "BD": "Dhaka",
			"MM": "Naypyidaw", "IQ": "Baghdad", "SY": "Damascus", "IL": "Jerusalem",
			"JO": "Amman", "LB": "Beirut", "AE": "Abu Dhabi", "QA": "Doha",
			"KW": "Kuwait City", "OM": "Muscat", "YE": "Sanaa", "AF": "Kabul",
			"NP": "Kathmandu", "LK": "Sri Jayawardenepura Kotte", "CU": "Havana",
			"VE": "Caracas", "EC": "Quito", "BO": "Sucre", "PY": "Asunción",
			"UY": "Montevideo", "CR": "San José", "PA": "Panama City",
			"HN": "Tegucigalpa", "GT": "Guatemala City", "NI": "Managua",
			"DO": "Santo Domingo", "HT": "Port-au-Prince", "JM": "Kingston",
			"TT": "Port of Spain", "SV": "San Salvador", "BZ": "Belmopan",
			"CI": "Yamoussoukro", "SN": "Dakar", "CM": "Yaoundé", "CD": "Kinshasa",
			"AO": "Luanda", "MZ": "Maputo", "ZW": "Harare", "ZM": "Lusaka",
			"BW": "Gaborone", "NA": "Windhoek", "UG": "Kampala", "RW": "Kigali",
			"SD": "Khartoum", "LY": "Tripoli", "TN": "Tunis",
			"HU": "Budapest", "CZ": "Prague", "SK": "Bratislava", "BG": "Sofia",
			"RS": "Belgrade", "HR": "Zagreb", "SI": "Ljubljana", "BA": "Sarajevo",
			"AL": "Tirana", "MK": "Skopje", "ME": "Podgorica", "XK": "Pristina",
			"LT": "Vilnius", "LV": "Riga", "EE": "Tallinn", "IE": "Dublin",
			"IS": "Reykjavik", "DK": "Copenhagen",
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

// NewMapRegionCatalog returns a built-in map region dataset with simplified
// country outlines (approximated polygons suitable for quiz rendering).
func NewMapRegionCatalog() *MapRegionCatalog {
	return &MapRegionCatalog{
		Regions: []MapRegion{
			// Europe
			{ID: "region-fr", CountryCode: "FR", GeoJSON: `{"type":"Polygon","coordinates":[[[-1.79,43.36],[-1.05,46.01],[2.57,51.07],[8.23,48.96],[7.59,47.58],[6.84,45.84],[3.12,43.21],[-1.79,43.36]]]}`},
			{ID: "region-de", CountryCode: "DE", GeoJSON: `{"type":"Polygon","coordinates":[[[5.87,47.27],[6.13,50.13],[5.99,51.80],[8.68,54.89],[14.12,53.93],[14.73,50.88],[13.60,48.97],[12.14,47.70],[7.70,47.54],[5.87,47.27]]]}`},
			{ID: "region-gb", CountryCode: "GB", GeoJSON: `{"type":"Polygon","coordinates":[[[-5.66,50.04],[-5.72,51.99],[-3.01,53.42],[-4.57,54.82],[-3.44,57.62],[-1.78,57.68],[-1.69,55.60],[1.68,52.13],[1.28,50.93],[-1.11,50.73],[-5.66,50.04]]]}`},
			{ID: "region-it", CountryCode: "IT", GeoJSON: `{"type":"Polygon","coordinates":[[[6.63,45.12],[13.76,46.52],[12.33,44.23],[15.52,41.93],[16.17,40.06],[15.69,39.01],[12.43,37.80],[15.10,36.65],[9.50,39.11],[8.13,40.93],[6.63,45.12]]]}`},
			{ID: "region-es", CountryCode: "ES", GeoJSON: `{"type":"Polygon","coordinates":[[[-9.39,43.02],[-1.79,43.36],[3.33,42.33],[3.33,40.56],[0.10,38.72],[-0.72,37.17],[-5.61,36.00],[-7.40,37.02],[-8.88,41.79],[-9.39,43.02]]]}`},
			{ID: "region-pl", CountryCode: "PL", GeoJSON: `{"type":"Polygon","coordinates":[[[14.12,53.93],[14.73,50.88],[18.85,49.50],[22.56,49.09],[24.03,50.62],[23.48,53.91],[14.12,53.93]]]}`},
			{ID: "region-se", CountryCode: "SE", GeoJSON: `{"type":"Polygon","coordinates":[[[11.03,58.86],[12.30,56.11],[16.37,56.49],[19.08,57.86],[18.25,59.78],[17.33,62.25],[14.79,66.13],[20.12,69.05],[18.10,68.56],[12.12,63.00],[11.03,58.86]]]}`},
			{ID: "region-no", CountryCode: "NO", GeoJSON: `{"type":"Polygon","coordinates":[[[4.99,58.08],[5.52,61.62],[8.40,63.36],[13.17,64.78],[14.79,66.13],[15.14,69.09],[25.78,71.19],[31.04,70.41],[27.41,68.91],[20.12,69.05],[18.10,68.56],[11.03,58.86],[4.99,58.08]]]}`},
			{ID: "region-fi", CountryCode: "FI", GeoJSON: `{"type":"Polygon","coordinates":[[[20.65,60.10],[21.07,63.00],[24.74,64.90],[25.90,69.62],[28.21,69.83],[30.03,65.67],[29.54,61.27],[27.80,60.54],[20.65,60.10]]]}`},
			{ID: "region-ua", CountryCode: "UA", GeoJSON: `{"type":"Polygon","coordinates":[[[22.14,48.42],[24.03,50.62],[31.79,52.10],[40.08,49.31],[38.01,47.07],[35.16,46.10],[33.55,45.13],[31.99,46.01],[28.72,45.22],[22.14,48.42]]]}`},
			{ID: "region-ro", CountryCode: "RO", GeoJSON: `{"type":"Polygon","coordinates":[[[22.14,48.42],[26.62,48.22],[28.72,45.22],[28.58,43.75],[22.88,43.83],[21.40,44.78],[20.87,46.23],[22.14,48.42]]]}`},
			{ID: "region-gr", CountryCode: "GR", GeoJSON: `{"type":"Polygon","coordinates":[[[19.37,40.28],[21.00,40.86],[26.04,41.33],[25.29,39.67],[23.70,37.94],[22.35,37.71],[21.67,38.48],[20.15,39.62],[19.37,40.28]]]}`},
			{ID: "region-pt", CountryCode: "PT", GeoJSON: `{"type":"Polygon","coordinates":[[[-9.53,37.01],[-7.40,37.02],[-6.93,39.03],[-8.17,40.83],[-8.88,41.79],[-9.39,43.02],[-8.15,42.08],[-9.53,37.01]]]}`},
			{ID: "region-nl", CountryCode: "NL", GeoJSON: `{"type":"Polygon","coordinates":[[[3.31,51.35],[5.99,51.80],[7.09,53.24],[6.07,53.51],[4.77,53.24],[3.37,51.37],[3.31,51.35]]]}`},
			{ID: "region-be", CountryCode: "BE", GeoJSON: `{"type":"Polygon","coordinates":[[[2.54,51.09],[6.41,51.83],[6.13,50.13],[5.87,49.44],[4.05,49.79],[2.54,51.09]]]}`},
			{ID: "region-ch", CountryCode: "CH", GeoJSON: `{"type":"Polygon","coordinates":[[[5.96,46.13],[6.84,45.84],[10.44,46.52],[10.45,47.58],[9.52,47.53],[8.56,47.81],[6.02,47.23],[5.96,46.13]]]}`},
			{ID: "region-at", CountryCode: "AT", GeoJSON: `{"type":"Polygon","coordinates":[[[9.52,47.53],[10.45,47.58],[12.14,47.70],[16.96,48.53],[17.16,48.01],[16.08,46.38],[13.60,46.57],[9.52,47.53]]]}`},

			// Americas
			{ID: "region-us", CountryCode: "US", GeoJSON: `{"type":"Polygon","coordinates":[[[-124.73,48.40],[-122.76,42.00],[-117.03,32.53],[-104.05,29.57],[-96.58,25.98],[-80.03,24.96],[-80.03,31.00],[-75.41,35.26],[-69.93,41.22],[-67.14,44.95],[-67.14,47.00],[-82.64,41.68],[-87.80,47.82],[-89.49,48.02],[-95.16,48.99],[-124.73,48.40]]]}`},
			{ID: "region-ca", CountryCode: "CA", GeoJSON: `{"type":"Polygon","coordinates":[[[-140.99,60.31],[-140.99,69.65],[-95.16,69.65],[-68.00,60.00],[-55.62,51.58],[-57.11,47.57],[-66.96,44.81],[-67.14,47.00],[-82.64,41.68],[-89.49,48.02],[-95.16,48.99],[-123.33,48.51],[-140.99,60.31]]]}`},
			{ID: "region-br", CountryCode: "BR", GeoJSON: `{"type":"Polygon","coordinates":[[[-73.99,2.31],[-60.17,5.24],[-51.65,4.14],[-34.79,-7.34],[-34.79,-12.42],[-38.91,-16.61],[-48.55,-28.67],[-53.37,-33.77],[-57.63,-30.22],[-57.83,-20.73],[-69.53,-10.95],[-73.99,2.31]]]}`},
			{ID: "region-mx", CountryCode: "MX", GeoJSON: `{"type":"Polygon","coordinates":[[[-117.03,32.53],[-115.11,30.19],[-112.07,24.83],[-105.00,19.34],[-96.56,15.65],[-88.60,18.51],[-87.18,21.54],[-90.34,21.04],[-97.14,25.97],[-104.05,29.57],[-117.03,32.53]]]}`},
			{ID: "region-ar", CountryCode: "AR", GeoJSON: `{"type":"Polygon","coordinates":[[[-73.42,-52.84],[-69.58,-55.20],[-65.12,-54.64],[-65.61,-47.24],[-65.46,-40.65],[-63.57,-38.59],[-57.63,-30.22],[-57.83,-20.73],[-65.20,-22.10],[-69.34,-17.95],[-73.42,-52.84]]]}`},
			{ID: "region-co", CountryCode: "CO", GeoJSON: `{"type":"Polygon","coordinates":[[[-75.37,11.06],[-73.11,12.44],[-71.12,12.11],[-66.87,1.25],[-69.34,-4.30],[-78.86,1.38],[-77.37,7.71],[-75.37,11.06]]]}`},
			{ID: "region-pe", CountryCode: "PE", GeoJSON: `{"type":"Polygon","coordinates":[[[-81.32,-4.23],[-75.24,-0.15],[-69.53,-10.95],[-69.34,-17.95],[-76.86,-18.34],[-81.32,-4.23]]]}`},
			{ID: "region-cl", CountryCode: "CL", GeoJSON: `{"type":"Polygon","coordinates":[[[-69.34,-17.95],[-67.19,-22.82],[-70.02,-27.09],[-71.22,-29.92],[-71.56,-33.53],[-72.42,-35.70],[-73.64,-40.83],[-75.64,-46.65],[-73.42,-52.84],[-71.70,-51.33],[-71.56,-33.53],[-69.34,-17.95]]]}`},

			// Asia
			{ID: "region-in", CountryCode: "IN", GeoJSON: `{"type":"Polygon","coordinates":[[[68.18,23.69],[72.66,21.36],[77.04,8.25],[80.18,12.75],[87.03,21.73],[92.67,22.04],[88.88,27.10],[80.13,28.79],[73.95,32.98],[68.18,23.69]]]}`},
			{ID: "region-cn", CountryCode: "CN", GeoJSON: `{"type":"Polygon","coordinates":[[[73.50,39.45],[80.22,49.22],[87.76,49.17],[109.49,42.46],[119.77,42.22],[134.77,48.37],[130.68,42.16],[124.32,39.83],[119.77,32.49],[120.71,22.00],[110.07,18.22],[108.49,21.54],[97.18,21.87],[79.17,27.42],[73.50,39.45]]]}`},
			{ID: "region-jp", CountryCode: "JP", GeoJSON: `{"type":"Polygon","coordinates":[[[129.41,33.32],[131.26,33.95],[135.68,33.47],[136.90,36.37],[140.69,35.17],[141.15,39.04],[140.31,41.20],[145.54,43.39],[145.01,42.50],[141.15,39.04],[140.69,35.17],[139.70,33.10],[132.16,33.68],[129.41,33.32]]]}`},
			{ID: "region-kr", CountryCode: "KR", GeoJSON: `{"type":"Polygon","coordinates":[[[126.10,37.80],[129.47,38.60],[129.57,36.05],[129.01,35.05],[126.57,34.01],[126.10,37.80]]]}`},
			{ID: "region-id", CountryCode: "ID", GeoJSON: `{"type":"Polygon","coordinates":[[[95.29,5.57],[108.70,5.91],[116.06,4.32],[119.11,-0.49],[120.04,-2.45],[140.97,-2.60],[141.00,-9.12],[120.77,-10.24],[114.09,-8.67],[105.26,-6.75],[95.29,5.57]]]}`},
			{ID: "region-th", CountryCode: "TH", GeoJSON: `{"type":"Polygon","coordinates":[[[97.37,18.44],[100.12,20.42],[104.06,19.68],[104.74,16.44],[105.60,15.57],[102.15,6.64],[100.09,5.97],[98.25,8.16],[98.77,10.59],[99.69,13.68],[97.37,18.44]]]}`},
			{ID: "region-pk", CountryCode: "PK", GeoJSON: `{"type":"Polygon","coordinates":[[[61.21,25.15],[66.38,25.22],[71.09,24.38],[73.95,32.98],[77.05,35.49],[75.16,37.13],[71.26,36.74],[66.35,36.95],[61.21,25.15]]]}`},
			{ID: "region-sa", CountryCode: "SA", GeoJSON: `{"type":"Polygon","coordinates":[[[34.63,29.10],[36.07,29.19],[37.00,31.51],[44.71,29.39],[50.17,26.69],[55.64,22.00],[52.00,19.00],[44.39,12.58],[41.84,16.92],[39.81,15.17],[36.43,15.92],[34.63,29.10]]]}`},
			{ID: "region-tr", CountryCode: "TR", GeoJSON: `{"type":"Polygon","coordinates":[[[26.04,41.33],[36.23,41.25],[43.06,41.21],[44.79,39.71],[44.02,36.80],[36.15,36.66],[32.79,36.03],[26.04,40.14],[26.04,41.33]]]}`},
			{ID: "region-ir", CountryCode: "IR", GeoJSON: `{"type":"Polygon","coordinates":[[[44.02,39.71],[48.59,38.62],[53.92,37.32],[61.21,36.64],[61.21,25.15],[57.00,25.49],[51.58,27.01],[48.84,30.44],[44.02,39.71]]]}`},

			// Africa
			{ID: "region-ng", CountryCode: "NG", GeoJSON: `{"type":"Polygon","coordinates":[[[2.69,6.26],[2.72,11.69],[5.65,13.74],[14.62,13.08],[13.08,7.72],[8.60,4.97],[2.69,6.26]]]}`},
			{ID: "region-za", CountryCode: "ZA", GeoJSON: `{"type":"Polygon","coordinates":[[[16.34,-28.58],[17.84,-24.77],[22.56,-25.54],[27.12,-23.57],[31.95,-25.96],[32.83,-26.74],[32.07,-28.97],[29.44,-29.64],[27.18,-29.94],[25.64,-33.64],[18.34,-34.14],[16.34,-28.58]]]}`},
			{ID: "region-eg", CountryCode: "EG", GeoJSON: `{"type":"Polygon","coordinates":[[[24.70,22.00],[36.87,22.00],[36.87,29.50],[34.22,31.32],[32.32,31.22],[25.17,31.56],[24.70,22.00]]]}`},
			{ID: "region-ke", CountryCode: "KE", GeoJSON: `{"type":"Polygon","coordinates":[[[33.89,-1.00],[41.58,-1.68],[41.86,3.92],[40.98,4.27],[34.97,4.71],[33.89,0.11],[34.18,-1.06],[33.89,-1.00]]]}`},
			{ID: "region-et", CountryCode: "ET", GeoJSON: `{"type":"Polygon","coordinates":[[[33.00,8.00],[35.95,11.74],[39.99,14.49],[42.35,12.54],[47.78,8.00],[46.95,4.86],[40.98,4.27],[34.97,4.71],[33.00,8.00]]]}`},
			{ID: "region-dz", CountryCode: "DZ", GeoJSON: `{"type":"Polygon","coordinates":[[[-1.12,35.71],[3.00,36.89],[8.57,36.94],[9.49,30.31],[9.06,24.28],[2.68,19.86],[-8.66,19.06],[-8.66,27.66],[-1.12,35.71]]]}`},
			{ID: "region-ma", CountryCode: "MA", GeoJSON: `{"type":"Polygon","coordinates":[[[-13.17,27.66],[-8.66,27.66],[-1.12,35.71],[-5.45,35.86],[-5.36,33.89],[-6.85,34.04],[-13.17,27.66]]]}`},
			{ID: "region-gh", CountryCode: "GH", GeoJSON: `{"type":"Polygon","coordinates":[[[-3.24,5.12],[-2.09,6.14],[-0.03,6.11],[1.19,6.10],[1.19,11.12],[-0.05,11.10],[-2.83,11.00],[-3.24,5.12]]]}`},
			{ID: "region-tz", CountryCode: "TZ", GeoJSON: `{"type":"Polygon","coordinates":[[[29.34,-1.31],[33.89,-1.00],[40.45,-2.51],[39.19,-4.68],[39.29,-10.40],[35.22,-11.57],[30.74,-8.34],[29.34,-1.31]]]}`},

			// Oceania
			{ID: "region-au", CountryCode: "AU", GeoJSON: `{"type":"Polygon","coordinates":[[[113.34,-25.35],[115.71,-34.35],[129.00,-31.68],[131.74,-31.68],[136.21,-35.03],[141.00,-38.06],[148.77,-40.77],[153.57,-28.64],[149.76,-22.31],[145.69,-15.00],[132.00,-11.37],[130.95,-12.37],[127.00,-13.59],[115.71,-34.35],[113.34,-25.35]]]}`},
			{ID: "region-nz", CountryCode: "NZ", GeoJSON: `{"type":"Polygon","coordinates":[[[166.51,-46.04],[168.40,-44.12],[171.86,-44.27],[172.97,-43.35],[173.20,-41.08],[174.78,-41.29],[176.20,-37.64],[174.44,-36.11],[172.79,-40.37],[166.51,-46.04]]]}`},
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
