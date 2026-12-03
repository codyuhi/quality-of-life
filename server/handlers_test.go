package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func initTestDB(t *testing.T) {
	if DB != nil {
		return
	}

	dbPath := filepath.Join(t.TempDir(), "test-qol.db")
	if err := InitDB(dbPath); err != nil {
		t.Fatalf("Failed to initialize test SQLite DB: %v", err)
	}

	_, err := DB.Exec(`
		INSERT INTO cities (geoname_id, name, full_name, latitude, longitude, population, timezone, country, continent, urban_area_slug)
		VALUES 
			(5391959, 'San Francisco', 'San Francisco, United States', 37.7749, -122.4194, 883305, 'America/Los_Angeles', 'United States', 'North America', 'san-francisco-bay-area'),
			(5128581, 'New York', 'New York, United States', 40.7128, -74.0060, 8419000, 'America/New_York', 'United States', 'North America', 'new-york')
		ON CONFLICT (geoname_id) DO NOTHING;
	`)
	if err != nil {
		t.Fatalf("Failed to seed test cities: %v", err)
	}

	_, err = DB.Exec(`
		INSERT INTO scores (
			urban_area_slug, housing, cost_of_living, startups, venture_capital,
			travel_connectivity, commute, business_freedom, safety, healthcare,
			education, environmental_quality, economy, taxation, internet_access,
			leisure_and_culture, tolerance, outdoors, summary, teleport_city_score
		) VALUES 
			('san-francisco-bay-area', 2.5, 3.0, 9.8, 9.9, 7.5, 4.5, 8.5, 6.0, 8.0, 8.2, 7.8, 8.5, 5.0, 9.0, 8.5, 8.0, 8.0, '<p>SF summary</p>', 70.5),
			('new-york', 2.0, 2.5, 9.5, 9.2, 8.5, 4.0, 8.0, 6.5, 8.2, 8.5, 7.0, 8.8, 4.5, 9.2, 9.5, 7.8, 7.5, '<p>NY summary</p>', 72.0)
		ON CONFLICT (urban_area_slug) DO NOTHING;
	`)
	if err != nil {
		t.Fatalf("Failed to seed test scores: %v", err)
	}
}

func getFirstGeonameIDAndSlug(t *testing.T) (int, string) {
	initTestDB(t)
	var id int
	var slug string
	err := DB.QueryRow("SELECT geoname_id, urban_area_slug FROM cities LIMIT 1").Scan(&id, &slug)
	if err != nil {
		t.Fatalf("no cities in test database: %v", err)
	}
	return id, slug
}

func TestGetBaseURL(t *testing.T) {
	// Standard HTTP request
	req1, _ := http.NewRequest("GET", "http://localhost:5001/api/cities/", nil)
	if url := getBaseURL(req1); url != "http://localhost:5001" {
		t.Errorf("expected http://localhost:5001, got %s", url)
	}

	// Reverse proxy with X-Forwarded-Proto and X-Forwarded-Host
	req2, _ := http.NewRequest("GET", "http://backend-svc:5001/api/cities/", nil)
	req2.Header.Set("X-Forwarded-Proto", "https")
	req2.Header.Set("X-Forwarded-Host", "quality-of-life.minipc.local")
	if url := getBaseURL(req2); url != "https://quality-of-life.minipc.local" {
		t.Errorf("expected https://quality-of-life.minipc.local, got %s", url)
	}
}

func TestSearchCitiesHandler(t *testing.T) {
	initTestDB(t)

	req, err := http.NewRequest("GET", "/api/cities/?search=San", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(SearchCitiesHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if _, ok := resp["_embedded"]; !ok {
		t.Errorf("Response missing _embedded key")
	}
	if _, ok := resp["count"]; !ok {
		t.Errorf("Response missing count key")
	}
}

func TestSearchCitiesMissingParam(t *testing.T) {
	req, err := http.NewRequest("GET", "/api/cities/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(SearchCitiesHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}

func TestCityDetailsHandler(t *testing.T) {
	id, _ := getFirstGeonameIDAndSlug(t)

	req, err := http.NewRequest("GET", "/api/cities/geonameid:"+strconv.Itoa(id)+"/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(CityDetailsHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if name, ok := resp["name"].(string); !ok || name == "" {
		t.Errorf("Response name is missing or invalid")
	}
}

func TestCityDetailsNotFound(t *testing.T) {
	initTestDB(t)

	req, err := http.NewRequest("GET", "/api/cities/geonameid:9999999/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(CityDetailsHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
	}
}

func TestUrbanAreaScoresHandler(t *testing.T) {
	_, slug := getFirstGeonameIDAndSlug(t)

	req, err := http.NewRequest("GET", "/api/urban_areas/slug:"+slug+"/scores/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UrbanAreaScoresHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned unexpected status: got %v", status)
	}
}

func TestUrbanAreaDetailsHandler(t *testing.T) {
	_, slug := getFirstGeonameIDAndSlug(t)

	req, err := http.NewRequest("GET", "/api/urban_areas/slug:"+slug+"/details/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UrbanAreaDetailsHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned unexpected status: got %v", status)
	}
}

func TestUrbanAreaImagesHandler(t *testing.T) {
	_, slug := getFirstGeonameIDAndSlug(t)

	req, err := http.NewRequest("GET", "/api/urban_areas/slug:"+slug+"/images/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(UrbanAreaImagesHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned unexpected status: got %v", status)
	}
}

func TestGenerateSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Portland-Maine", "portland-maine"},
		{"San Francisco Bay Area-California", "san-francisco-bay-area-california"},
		{"Tel Aviv-Israel", "tel-aviv-israel"},
		{"St. Louis-Missouri", "st-louis-missouri"},
	}

	for _, tt := range tests {
		got := generateSlug(tt.input)
		if got != tt.expected {
			t.Errorf("generateSlug(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestHealthzHandler(t *testing.T) {
	initTestDB(t)

	req, _ := http.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()
	HealthzHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for connected DB, got %d", rr.Code)
	}
}

func TestHealthzHandlerNilDB(t *testing.T) {
	origDB := DB
	DB = nil
	defer func() { DB = origDB }()

	req, _ := http.NewRequest("GET", "/healthz", nil)
	rr := httptest.NewRecorder()
	HealthzHandler(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 for nil DB, got %d", rr.Code)
	}
}

func TestCityCountHandler(t *testing.T) {
	initTestDB(t)

	req, _ := http.NewRequest("GET", "/api/cities/count", nil)
	rr := httptest.NewRecorder()
	CityCountHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestCityCountHandlerNilDB(t *testing.T) {
	origDB := DB
	DB = nil
	defer func() { DB = origDB }()

	req, _ := http.NewRequest("GET", "/api/cities/count", nil)
	rr := httptest.NewRecorder()
	CityCountHandler(rr, req)

	if rr.Code != http.StatusInternalServerError && rr.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 500 or 503 for nil DB, got %d", rr.Code)
	}
}

func TestListCitiesHandlerNilDB(t *testing.T) {
	origDB := DB
	DB = nil
	defer func() { DB = origDB }()

	req, _ := http.NewRequest("GET", "/api/cities", nil)
	rr := httptest.NewRecorder()
	ListCitiesHandler(rr, req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 for nil DB, got %d", rr.Code)
	}
}

func TestListCitiesHandler(t *testing.T) {
	initTestDB(t)

	// Test default population sorting
	req, err := http.NewRequest("GET", "/api/cities?page=1&limit=5", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	ListCitiesHandler(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	cities, ok := resp["cities"].([]interface{})
	if !ok || len(cities) == 0 {
		t.Errorf("expected non-empty cities array in response")
	}
	pagination, ok := resp["pagination"].(map[string]interface{})
	if !ok {
		t.Errorf("expected pagination object in response")
	} else {
		if sortBy, ok := pagination["sort_by"].(string); !ok || sortBy != "population" {
			t.Errorf("expected sort_by population, got %v", pagination["sort_by"])
		}
	}

	// Test distance sorting with lat/lon
	reqGeo, err := http.NewRequest("GET", "/api/cities?page=1&limit=5&lat=40.7128&lon=-74.0060", nil)
	if err != nil {
		t.Fatal(err)
	}
	rrGeo := httptest.NewRecorder()
	ListCitiesHandler(rrGeo, reqGeo)

	if status := rrGeo.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var respGeo map[string]interface{}
	if err := json.NewDecoder(rrGeo.Body).Decode(&respGeo); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	paginationGeo, ok := respGeo["pagination"].(map[string]interface{})
	if ok {
		if sortBy, ok := paginationGeo["sort_by"].(string); !ok || sortBy != "distance" {
			t.Errorf("expected sort_by distance, got %v", paginationGeo["sort_by"])
		}
	}
}

func TestUrbanAreaImageFileHandlerMissingSlug(t *testing.T) {
	req, _ := http.NewRequest("GET", "/api/urban_areas/image-file", nil)
	rr := httptest.NewRecorder()
	UrbanAreaImageFileHandler(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing slug, got %d", rr.Code)
	}
}

func TestUrbanAreaImagesHandlerFormatting(t *testing.T) {
	initTestDB(t)

	req, _ := http.NewRequest("GET", "/api/urban_areas/slug:san-francisco-bay-area/images/", nil)
	rr := httptest.NewRecorder()
	UrbanAreaImagesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rr.Code)
	}

	var resp CityImageResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp.Photos) == 0 {
		t.Errorf("expected photos array in response")
	} else {
		if !strings.Contains(resp.Photos[0].Image.Mobile, "/api/urban_areas/slug:san-francisco-bay-area/image-file") {
			t.Errorf("expected mobile image URL to point to image-file endpoint, got %s", resp.Photos[0].Image.Mobile)
		}
	}
}

func TestFixFallbackCoordinatesAndProximityOrder(t *testing.T) {
	initTestDB(t)

	// Insert Wroclaw with bad (37.0, -122.0) fallback coords and Portland, OR with real coords
	_, err := DB.Exec(`
		INSERT OR REPLACE INTO cities (geoname_id, name, full_name, latitude, longitude, population, timezone, country, continent, urban_area_slug)
		VALUES
			(1000264, 'Wroclaw', 'Wroclaw, Poland', 37.0, -122.0, 500000, 'UTC', 'Poland', 'Europe', 'wroclaw-poland'),
			(5746545, 'Portland', 'Portland, United States', 45.5167, -122.6667, 652503, 'America/Los_Angeles', 'United States', 'North America', 'portland-oregon')
	`)
	if err != nil {
		t.Fatalf("failed to seed proximity test cities: %v", err)
	}

	if err := FixFallbackCoordinates(); err != nil {
		t.Fatalf("FixFallbackCoordinates failed: %v", err)
	}

	// Verify Wroclaw coordinates were repaired to Poland
	var lat, lon float64
	if err := DB.QueryRow("SELECT latitude, longitude FROM cities WHERE urban_area_slug = 'wroclaw-poland'").Scan(&lat, &lon); err != nil {
		t.Fatalf("failed to query repaired Wroclaw: %v", err)
	}
	if lat < 50.0 || lon < 16.0 {
		t.Errorf("expected Wroclaw coords in Poland (~51.1, 17.0), got (%v, %v)", lat, lon)
	}

	// Query from Utah (Salt Lake City: 40.7608, -111.8910)
	req, _ := http.NewRequest("GET", "/api/cities?page=1&limit=20&lat=40.7608&lon=-111.8910", nil)
	rr := httptest.NewRecorder()
	ListCitiesHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rr.Code)
	}

	var resp struct {
		Cities []struct {
			Name       string   `json:"name"`
			Slug       string   `json:"urban_area_slug"`
			DistanceKM *float64 `json:"distance_km"`
		} `json:"cities"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode proximity response: %v", err)
	}

	portlandIdx, wroclawIdx := -1, -1
	for i, c := range resp.Cities {
		if c.Slug == "portland-oregon" {
			portlandIdx = i
		}
		if c.Slug == "wroclaw-poland" {
			wroclawIdx = i
		}
	}
	if portlandIdx == -1 || wroclawIdx == -1 {
		t.Fatalf("expected both Portland and Wroclaw in results, got portland=%d wroclaw=%d", portlandIdx, wroclawIdx)
	}
	if portlandIdx >= wroclawIdx {
		t.Errorf("expected Portland (idx %d) to rank closer to Utah than Wroclaw (idx %d)", portlandIdx, wroclawIdx)
	}
}

func TestCityScoresListAndMatchHandlers(t *testing.T) {
	initTestDB(t)

	// Ensure a high-cost-of-living-score city exists to verify weight sensitivity
	_, err := DB.Exec(`
		INSERT OR REPLACE INTO cities (geoname_id, name, full_name, latitude, longitude, population, timezone, country, continent, urban_area_slug)
		VALUES (900001, 'Budgetville', 'Budgetville, Testland', 40.0, -100.0, 200000, 'UTC', 'Testland', 'North America', 'budgetville')
	`)
	if err != nil {
		t.Fatalf("failed to seed Budgetville: %v", err)
	}
	_, err = DB.Exec(`
		INSERT OR REPLACE INTO scores (
			urban_area_slug, housing, cost_of_living, startups, venture_capital,
			travel_connectivity, commute, business_freedom, safety, healthcare,
			education, environmental_quality, economy, taxation, internet_access,
			leisure_and_culture, tolerance, outdoors, summary, teleport_city_score
		) VALUES (
			'budgetville', 9.5, 9.8, 2.0, 1.5, 4.0, 6.0, 5.0, 4.0, 4.0,
			5.0, 6.0, 3.0, 9.5, 4.0, 4.0, 5.0, 4.0, '<p>Budget summary</p>', 52.0
		)
	`)
	if err != nil {
		t.Fatalf("failed to seed Budgetville scores: %v", err)
	}

	// 1. Test /api/cities/scores
	reqScores, _ := http.NewRequest("GET", "/api/cities/scores", nil)
	rrScores := httptest.NewRecorder()
	CityScoresListHandler(rrScores, reqScores)
	if rrScores.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/cities/scores, got %d", rrScores.Code)
	}
	var scoresResp struct {
		Cities []CityWithScoresItem `json:"cities"`
		Total  int                  `json:"total"`
	}
	if err := json.NewDecoder(rrScores.Body).Decode(&scoresResp); err != nil {
		t.Fatalf("failed to decode /api/cities/scores: %v", err)
	}
	if scoresResp.Total < 3 || len(scoresResp.Cities) < 3 {
		t.Errorf("expected at least 3 cities with scores, got %d", scoresResp.Total)
	}

	// 2. Test /api/cities/match prioritizing Cost of Living + Taxation (Budgetville should win)
	reqBudget, _ := http.NewRequest("GET", "/api/cities/match?cost_of_living=5&taxation=5&safety=1&healthcare=1&outdoors_leisure=1&economy=1&internet_access=1&limit=10", nil)
	rrBudget := httptest.NewRecorder()
	MatchCitiesHandler(rrBudget, reqBudget)
	if rrBudget.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/cities/match, got %d", rrBudget.Code)
	}
	var matchBudget struct {
		Matches []CityWithScoresItem `json:"matches"`
	}
	if err := json.NewDecoder(rrBudget.Body).Decode(&matchBudget); err != nil {
		t.Fatalf("failed to decode match response: %v", err)
	}
	if len(matchBudget.Matches) == 0 || matchBudget.Matches[0].UrbanAreaSlug != "budgetville" {
		t.Errorf("expected budgetville to rank #1 for budget weights, got %+v", matchBudget.Matches)
	}
	if matchBudget.Matches[0].MatchPercentage == nil || *matchBudget.Matches[0].MatchPercentage <= 0 {
		t.Errorf("expected positive match_percentage")
	}

	// 3. Test /api/cities/match prioritizing Economy + Internet + Healthcare (NY or SF should beat Budgetville)
	reqTech, _ := http.NewRequest("GET", "/api/cities/match?cost_of_living=1&taxation=1&safety=5&healthcare=5&outdoors_leisure=5&economy=5&internet_access=5&limit=10", nil)
	rrTech := httptest.NewRecorder()
	MatchCitiesHandler(rrTech, reqTech)
	var matchTech struct {
		Matches []CityWithScoresItem `json:"matches"`
	}
	if err := json.NewDecoder(rrTech.Body).Decode(&matchTech); err != nil {
		t.Fatalf("failed to decode tech match response: %v", err)
	}
	if len(matchTech.Matches) == 0 || matchTech.Matches[0].UrbanAreaSlug == "budgetville" {
		t.Errorf("expected NY/SF to rank #1 for tech/safety/health weights, got %+v", matchTech.Matches[0].UrbanAreaSlug)
	}
}
