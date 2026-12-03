package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// Helper to write JSON error
func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// Helper to extract base URL from request, respecting reverse proxy headers
func getBaseURL(r *http.Request) string {
	scheme := "http"
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	} else if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if fHost := r.Header.Get("X-Forwarded-Host"); fHost != "" {
		host = fHost
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}

// Enable CORS and common headers
func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

// HealthzHandler checks database connectivity and table readiness
func HealthzHandler(w http.ResponseWriter, r *http.Request) {
	if DB == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not connected")
		return
	}

	if err := DB.Ping(); err != nil {
		log.Printf("Health check failed - DB ping error: %v", err)
		writeError(w, http.StatusServiceUnavailable, "Database ping failed")
		return
	}

	var exists bool
	err := DB.QueryRow("SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'cities')").Scan(&exists)
	if err != nil || !exists {
		log.Println("Health check - cities table missing, triggering background initialization")
		go func() {
			if err := SeedDatabase(); err != nil {
				log.Printf("Seeder warnings or errors: %v", err)
			}
		}()
		writeError(w, http.StatusServiceUnavailable, "Database initializing")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func handleDBError(w http.ResponseWriter, err error, defaultMsg string) {
	if strings.Contains(err.Error(), "no such table") || strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "42P01") {
		go func() {
			if err := SeedDatabase(); err != nil {
				log.Printf("Seeder warnings or errors: %v", err)
			}
		}()
		writeError(w, http.StatusServiceUnavailable, "Database initializing, please retry shortly")
		return
	}
	writeError(w, http.StatusInternalServerError, defaultMsg)
}

// CityCountHandler handles GET /api/cities/count or GET /api/cities/?count=true
func CityCountHandler(w http.ResponseWriter, r *http.Request) {
	if DB == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not connected")
		return
	}

	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM cities").Scan(&count)
	if err != nil {
		log.Printf("Error querying city count: %v", err)
		handleDBError(w, err, "Failed to query city count")
		return
	}

	expected := 266
	response := map[string]interface{}{
		"count":           count,
		"expected":        expected,
		"is_fully_seeded": count >= expected,
		"percentage":      float64(count) / float64(expected) * 100.0,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// SearchCitiesHandler handles GET /api/cities/?search=:searchTerm
func SearchCitiesHandler(w http.ResponseWriter, r *http.Request) {
	searchTerm := r.URL.Query().Get("search")
	if searchTerm == "" {
		writeError(w, http.StatusBadRequest, "Missing search query parameter")
		return
	}

	searchPattern := "%" + strings.ToLower(searchTerm) + "%"
	query := `
		SELECT geoname_id, name, full_name
		FROM cities
		WHERE LOWER(name) LIKE ?1 OR LOWER(country) LIKE ?1 OR LOWER(full_name) LIKE ?1
		LIMIT 10
	`
	rows, err := DB.Query(query, searchPattern)
	if err != nil {
		log.Printf("Error searching cities: %v", err)
		handleDBError(w, err, "Database search failed")
		return
	}
	defer rows.Close()

	type SearchResultItem struct {
		Links struct {
			CityItem struct {
				Href string `json:"href"`
			} `json:"city:item"`
		} `json:"_links"`
		MatchingAlternateNames []map[string]string `json:"matching_alternate_names"`
		MatchingFullName       string              `json:"matching_full_name"`
	}

	var results []SearchResultItem
	baseURL := getBaseURL(r)

	for rows.Next() {
		var id int
		var name, fullName string
		if err := rows.Scan(&id, &name, &fullName); err != nil {
			continue
		}

		item := SearchResultItem{
			MatchingFullName: fullName,
			MatchingAlternateNames: []map[string]string{},
		}
		item.Links.CityItem.Href = fmt.Sprintf("%s/api/cities/geonameid:%d/", baseURL, id)
		results = append(results, item)
	}

	response := map[string]interface{}{
		"_embedded": map[string]interface{}{
			"city:search-results": results,
		},
		"_links": map[string]interface{}{
			"self": map[string]interface{}{
				"href": fmt.Sprintf("%s/api/cities/?search=%s", baseURL, url.QueryEscape(searchTerm)),
			},
		},
		"count": len(results),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// CityDetailsHandler handles GET /api/cities/geonameid::id/
func CityDetailsHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	// Expect /api/cities/geonameid:ID/ or /api/cities/geonameid:ID
	parts := strings.Split(path, ":")
	if len(parts) < 2 {
		writeError(w, http.StatusBadRequest, "Invalid URL format")
		return
	}
	idStr := strings.TrimSuffix(parts[len(parts)-1], "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid city ID")
		return
	}

	var name, fullName, timezone, country, continent, slug string
	var lat, lon float64
	var population int

	query := `
		SELECT name, full_name, latitude, longitude, population, timezone, country, continent, urban_area_slug
		FROM cities
		WHERE geoname_id = ?
	`
	err = DB.QueryRow(query, id).Scan(&name, &fullName, &lat, &lon, &population, &timezone, &country, &continent, &slug)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "City not found")
		return
	} else if err != nil {
		log.Printf("Error fetching city details: %v", err)
		handleDBError(w, err, "Database error")
		return
	}

	applyKnownCityFallback(slug, &lat, &lon, &population, &timezone)

	baseURL := getBaseURL(r)

	response := map[string]interface{}{
		"geoname_id": id,
		"name":       name,
		"full_name":  fullName,
		"location": map[string]interface{}{
			"latlon": map[string]interface{}{
				"latitude":  lat,
				"longitude": lon,
			},
		},
		"population": population,
		"_links": map[string]interface{}{
			"self": map[string]interface{}{
				"href": fmt.Sprintf("%s/api/cities/geonameid:%d/", baseURL, id),
			},
			"city:timezone": map[string]interface{}{
				"name": timezone,
			},
			"city:country": map[string]interface{}{
				"name": country,
			},
			"city:urban_area": map[string]interface{}{
				"href": fmt.Sprintf("%s/api/urban_areas/slug:%s/", baseURL, slug),
				"name": name,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// UrbanAreaScoresHandler handles GET /api/urban_areas/slug::slug/scores/ and GET /api/urban_areas/slug::slug/scores
func UrbanAreaScoresHandler(w http.ResponseWriter, r *http.Request) {
	slug := extractSlugFromPath(r.URL.Path)
	if slug == "" {
		writeError(w, http.StatusBadRequest, "Missing slug")
		return
	}

	var housing, costOfLiving, startups, ventureCapital, travelConnectivity, commute, businessFreedom, safety, healthcare, education, environmentalQuality, economy, taxation, internetAccess, leisureCulture, tolerance, outdoors float32
	var summary string
	var cityScore float32

	query := `
		SELECT housing, cost_of_living, startups, venture_capital, travel_connectivity, commute,
		       business_freedom, safety, healthcare, education, environmental_quality, economy,
		       taxation, internet_access, leisure_and_culture, tolerance, outdoors, summary, teleport_city_score
		FROM scores
		WHERE urban_area_slug = ?
	`
	err := DB.QueryRow(query, slug).Scan(
		&housing, &costOfLiving, &startups, &ventureCapital, &travelConnectivity, &commute,
		&businessFreedom, &safety, &healthcare, &education, &environmentalQuality, &economy,
		&taxation, &internetAccess, &leisureCulture, &tolerance, &outdoors, &summary, &cityScore,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Scores not found for this slug")
		return
	} else if err != nil {
		log.Printf("Error fetching scores: %v", err)
		handleDBError(w, err, "Database error")
		return
	}

	categories := []map[string]interface{}{
		{"color": "#f3c32c", "name": "Housing", "score_out_of_10": housing},
		{"color": "#f3d630", "name": "Cost of Living", "score_out_of_10": costOfLiving},
		{"color": "#f4eb33", "name": "Startups", "score_out_of_10": startups},
		{"color": "#d2ed31", "name": "Venture Capital", "score_out_of_10": ventureCapital},
		{"color": "#7adc29", "name": "Travel Connectivity", "score_out_of_10": travelConnectivity},
		{"color": "#36cc24", "name": "Commute", "score_out_of_10": commute},
		{"color": "#19ad51", "name": "Business Freedom", "score_out_of_10": businessFreedom},
		{"color": "#0d6999", "name": "Safety", "score_out_of_10": safety},
		{"color": "#051fa5", "name": "Healthcare", "score_out_of_10": healthcare},
		{"color": "#150e78", "name": "Education", "score_out_of_10": education},
		{"color": "#3d14a4", "name": "Environmental Quality", "score_out_of_10": environmentalQuality},
		{"color": "#5c14a1", "name": "Economy", "score_out_of_10": economy},
		{"color": "#88149f", "name": "Taxation", "score_out_of_10": taxation},
		{"color": "#b9117d", "name": "Internet Access", "score_out_of_10": internetAccess},
		{"color": "#d10d54", "name": "Leisure & Culture", "score_out_of_10": leisureCulture},
		{"color": "#e70c26", "name": "Tolerance", "score_out_of_10": tolerance},
		{"color": "#f1351b", "name": "Outdoors", "score_out_of_10": outdoors},
	}

	response := map[string]interface{}{
		"categories":          categories,
		"summary":             summary,
		"teleport_city_score": cityScore,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// UrbanAreaDetailsHandler handles GET /api/urban_areas/slug::slug/details/ and GET /api/urban_areas/slug::slug/details
func UrbanAreaDetailsHandler(w http.ResponseWriter, r *http.Request) {
	slug := extractSlugFromPath(r.URL.Path)
	if slug == "" {
		writeError(w, http.StatusBadRequest, "Missing slug")
		return
	}

	// Fetch scores for this city to procedurally generate detailed indices
	var housing, costOfLiving, safety, healthcare, education, environmentalQuality, economy, businessFreedom float32
	query := `
		SELECT housing, cost_of_living, safety, healthcare, education, environmental_quality, economy, business_freedom
		FROM scores
		WHERE urban_area_slug = ?
	`
	err := DB.QueryRow(query, slug).Scan(
		&housing, &costOfLiving, &safety, &healthcare, &education, &environmentalQuality, &economy, &businessFreedom,
	)

	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "City scores not found for details")
		return
	} else if err != nil {
		log.Printf("Error fetching scores for details: %v", err)
		handleDBError(w, err, "Database error")
		return
	}

	// Procedurally generate category data
	categories := []map[string]interface{}{
		{
			"id":    "COST-OF-LIVING",
			"label": "Cost of Living",
			"data": []map[string]interface{}{
				{"id": "RENT-INDEX", "label": "Rent Index", "type": "float", "float_value": (10 - housing) * 10},
				{"id": "CPI-INDEX", "label": "Consumer Price Index", "type": "float", "float_value": (10 - costOfLiving) * 10},
			},
		},
		{
			"id":    "HEALTHCARE",
			"label": "Healthcare",
			"data": []map[string]interface{}{
				{"id": "QUALITY-OF-CARE", "label": "Healthcare Quality Index", "type": "float", "float_value": healthcare * 10},
			},
		},
		{
			"id":    "SAFETY",
			"label": "Safety",
			"data": []map[string]interface{}{
				{"id": "SAFETY-INDEX", "label": "Safety Index", "type": "float", "float_value": safety * 10},
				{"id": "CRIME-INDEX", "label": "Crime Index", "type": "float", "float_value": (10 - safety) * 10},
			},
		},
		{
			"id":    "BUSINESS-FREEDOM",
			"label": "Business Freedom",
			"data": []map[string]interface{}{
				{"id": "BUSINESS-FREEDOM-SCORE", "label": "Business Freedom Index", "type": "float", "float_value": businessFreedom * 10},
			},
		},
		{
			"id":    "EDUCATION",
			"label": "Education",
			"data": []map[string]interface{}{
				{"id": "QUALITY-OF-EDUCATION", "label": "Education Quality Index", "type": "float", "float_value": education * 10},
			},
		},
		{
			"id":    "ENVIRONMENT",
			"label": "Environmental Quality",
			"data": []map[string]interface{}{
				{"id": "ENVIRONMENT-INDEX", "label": "Environmental Quality Index", "type": "float", "float_value": environmentalQuality * 10},
			},
		},
		{
			"id":    "ECONOMY",
			"label": "Economy",
			"data": []map[string]interface{}{
				{"id": "ECONOMIC-HEALTH", "label": "Economic Health Index", "type": "float", "float_value": economy * 10},
			},
		},
	}

	response := map[string]interface{}{
		"categories": categories,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// UrbanAreaImagesHandler handles GET /api/urban_areas/slug::slug/images/ and GET /api/urban_areas/slug::slug/images
func UrbanAreaImagesHandler(w http.ResponseWriter, r *http.Request) {
	slug := extractSlugFromPath(r.URL.Path)
	if slug == "" {
		writeError(w, http.StatusBadRequest, "Missing slug")
		return
	}

	// Fetch city's official name
	var name string
	if DB != nil {
		err := DB.QueryRow("SELECT name FROM cities WHERE urban_area_slug = ?", slug).Scan(&name)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "City slug not found")
			return
		} else if err != nil {
			log.Printf("Error fetching city name for image: %v", err)
			handleDBError(w, err, "Database error")
			return
		}
	} else {
		name = strings.ReplaceAll(slug, "-", " ")
	}

	ctx := r.Context()
	if s3Client != nil && !HasCachedImage(ctx, slug) {
		writeError(w, http.StatusNotFound, "City image not found in storage")
		return
	}

	baseURL := getBaseURL(r)
	localImageURL := fmt.Sprintf("%s/api/urban_areas/slug:%s/image-file", baseURL, slug)

	res := CityImageResponse{}
	res.Photos = append(res.Photos, struct {
		Image struct {
			Mobile string `json:"mobile"`
			Web    string `json:"web"`
		} `json:"image"`
		Attribution struct {
			Photographer string `json:"photographer"`
			Site         string `json:"site"`
			Source       string `json:"source"`
			License      string `json:"license"`
		} `json:"attribution"`
	}{})
	res.Photos[0].Image.Mobile = localImageURL
	res.Photos[0].Image.Web = localImageURL
	res.Photos[0].Attribution.Photographer = "Homelab MinIO S3"
	res.Photos[0].Attribution.Site = "Local Storage"
	res.Photos[0].Attribution.Source = localImageURL
	res.Photos[0].Attribution.License = "Local Storage"

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

// UrbanAreaImageFileHandler streams cached city images from MinIO S3
func UrbanAreaImageFileHandler(w http.ResponseWriter, r *http.Request) {
	slug := extractSlugFromPath(r.URL.Path)
	if slug == "" {
		writeError(w, http.StatusBadRequest, "Missing slug")
		return
	}

	ctx := r.Context()

	// Check if cached in S3
	if s3Client != nil {
		reader, contentType, err := GetCachedImage(ctx, slug)
		if err == nil && reader != nil {
			defer reader.Close()
			w.Header().Set("Content-Type", contentType)
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			w.Header().Set("ETag", fmt.Sprintf("\"%s\"", slug))
			_, _ = io.Copy(w, reader)
			return
		}
	}

	writeError(w, http.StatusNotFound, "Image not found")
}

// Extract slug from URL paths like /api/urban_areas/slug:san-francisco-bay-area/scores/
func extractSlugFromPath(path string) string {
	parts := strings.Split(path, "slug:")
	if len(parts) < 2 {
		return ""
	}
	slugPart := parts[1]
	// Remove anything trailing, e.g. /scores/ or /images/
	endIdx := strings.Index(slugPart, "/")
	if endIdx != -1 {
		return slugPart[:endIdx]
	}
	return slugPart
}

type CityImageResponse struct {
	Photos []struct {
		Image struct {
			Mobile string `json:"mobile"`
			Web    string `json:"web"`
		} `json:"image"`
		Attribution struct {
			Photographer string `json:"photographer"`
			Site         string `json:"site"`
			Source       string `json:"source"`
			License      string `json:"license"`
		} `json:"attribution"`
	} `json:"photos"`
}


// ListCitiesHandler handles GET /api/cities/ with pagination and optional lat/lon location-based sorting
func haversineKM(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKM = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return math.Round(earthRadiusKM*c*10.0) / 10.0
}

func ListCitiesHandler(w http.ResponseWriter, r *http.Request) {
	if DB == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not connected")
		return
	}

	page := 1
	limit := 12
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	offset := (page - 1) * limit

	var totalCities int
	err := DB.QueryRow("SELECT COUNT(*) FROM cities").Scan(&totalCities)
	if err != nil {
		log.Printf("Error counting cities in ListCitiesHandler: %v", err)
		handleDBError(w, err, "Database error counting cities")
		return
	}

	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")
	sortBy := "population"

	var rows *sql.Rows
	baseURL := getBaseURL(r)

	type CityItemLink struct {
		Href string `json:"href"`
	}
	type CityLinks struct {
		CityItem CityItemLink `json:"city:item"`
	}
	type CitySummaryItem struct {
		GeonameID     int       `json:"geoname_id"`
		Name          string    `json:"name"`
		FullName      string    `json:"full_name"`
		Country       string    `json:"country"`
		Continent     string    `json:"continent"`
		Population    int       `json:"population"`
		Latitude      float64   `json:"latitude"`
		Longitude     float64   `json:"longitude"`
		UrbanAreaSlug string    `json:"urban_area_slug"`
		DistanceKM    *float64  `json:"distance_km,omitempty"`
		Links         CityLinks `json:"_links"`
	}

	cities := []CitySummaryItem{}

	hasUserCoords := false
	var userLat, userLon float64
	if latStr != "" && lonStr != "" {
		parsedLat, errLat := strconv.ParseFloat(latStr, 64)
		parsedLon, errLon := strconv.ParseFloat(lonStr, 64)
		if errLat == nil && errLon == nil {
			hasUserCoords = true
			userLat = parsedLat
			userLon = parsedLon
			sortBy = "distance"
		}
	}

	if hasUserCoords {
		query := `
			SELECT geoname_id, name, full_name, country, continent, population, latitude, longitude, urban_area_slug
			FROM cities
		`
		rows, err = DB.Query(query)
	} else {
		sortBy = "population"
		query := `
			SELECT geoname_id, name, full_name, country, continent, population, latitude, longitude, urban_area_slug
			FROM cities
			ORDER BY population DESC NULLS LAST, name ASC
			LIMIT ?1 OFFSET ?2
		`
		rows, err = DB.Query(query, limit, offset)
	}

	if err != nil {
		log.Printf("Error querying cities list: %v", err)
		handleDBError(w, err, "Database error querying cities")
		return
	}
	defer rows.Close()

	for rows.Next() {
		var item CitySummaryItem
		if err := rows.Scan(
			&item.GeonameID,
			&item.Name,
			&item.FullName,
			&item.Country,
			&item.Continent,
			&item.Population,
			&item.Latitude,
			&item.Longitude,
			&item.UrbanAreaSlug,
		); err != nil {
			log.Printf("Error scanning city row: %v", err)
			continue
		}
		applyKnownCityFallback(item.UrbanAreaSlug, &item.Latitude, &item.Longitude, &item.Population, nil)
		if hasUserCoords {
			distVal := haversineKM(userLat, userLon, item.Latitude, item.Longitude)
			item.DistanceKM = &distVal
		}
		item.Links.CityItem.Href = fmt.Sprintf("%s/api/cities/geonameid:%d/", baseURL, item.GeonameID)
		cities = append(cities, item)
	}

	if hasUserCoords {
		sort.Slice(cities, func(i, j int) bool {
			di := math.MaxFloat64
			if cities[i].DistanceKM != nil {
				di = *cities[i].DistanceKM
			}
			dj := math.MaxFloat64
			if cities[j].DistanceKM != nil {
				dj = *cities[j].DistanceKM
			}
			if di != dj {
				return di < dj
			}
			if cities[i].Population != cities[j].Population {
				return cities[i].Population > cities[j].Population
			}
			return cities[i].Name < cities[j].Name
		})
		if offset >= len(cities) {
			cities = []CitySummaryItem{}
		} else {
			end := offset + limit
			if end > len(cities) {
				end = len(cities)
			}
			cities = cities[offset:end]
		}
	}

	totalPages := 0
	if limit > 0 {
		totalPages = (totalCities + limit - 1) / limit
	}

	response := map[string]interface{}{
		"cities": cities,
		"pagination": map[string]interface{}{
			"total_cities": totalCities,
			"page":         page,
			"limit":        limit,
			"total_pages":  totalPages,
			"has_next":     page < totalPages,
			"has_prev":     page > 1,
			"sort_by":      sortBy,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

type MatcherCategoryScores struct {
	CostOfLiving    float64 `json:"cost_of_living"`
	Taxation        float64 `json:"taxation"`
	Safety          float64 `json:"safety"`
	Healthcare      float64 `json:"healthcare"`
	OutdoorsLeisure float64 `json:"outdoors_leisure"`
	Outdoors        float64 `json:"outdoors"`
	LeisureCulture  float64 `json:"leisure_and_culture"`
	Economy         float64 `json:"economy"`
	InternetAccess  float64 `json:"internet_access"`
}

type CityWithScoresItem struct {
	GeonameID         int                   `json:"geoname_id"`
	Name              string                `json:"name"`
	FullName          string                `json:"full_name"`
	Country           string                `json:"country"`
	Continent         string                `json:"continent"`
	Population        int                   `json:"population"`
	UrbanAreaSlug     string                `json:"urban_area_slug"`
	TeleportCityScore float64               `json:"teleport_city_score"`
	Scores            MatcherCategoryScores `json:"scores"`
	WeightedScore     *float64              `json:"weighted_score,omitempty"`
	MatchPercentage   *float64              `json:"match_percentage,omitempty"`
	Rank              *int                  `json:"rank,omitempty"`
	Links             struct {
		CityItem struct {
			Href string `json:"href"`
		} `json:"city:item"`
	} `json:"_links"`
}

func queryCitiesWithScores(baseURL string) ([]CityWithScoresItem, error) {
	query := `
		SELECT c.geoname_id, c.name, c.full_name, c.country, c.continent, c.population, c.urban_area_slug,
		       s.cost_of_living, s.taxation, s.safety, s.healthcare, s.outdoors, s.leisure_and_culture,
		       s.economy, s.internet_access, s.teleport_city_score
		FROM cities c
		INNER JOIN scores s ON c.urban_area_slug = s.urban_area_slug
		ORDER BY c.name ASC
	`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CityWithScoresItem
	for rows.Next() {
		var item CityWithScoresItem
		if err := rows.Scan(
			&item.GeonameID,
			&item.Name,
			&item.FullName,
			&item.Country,
			&item.Continent,
			&item.Population,
			&item.UrbanAreaSlug,
			&item.Scores.CostOfLiving,
			&item.Scores.Taxation,
			&item.Scores.Safety,
			&item.Scores.Healthcare,
			&item.Scores.Outdoors,
			&item.Scores.LeisureCulture,
			&item.Scores.Economy,
			&item.Scores.InternetAccess,
			&item.TeleportCityScore,
		); err != nil {
			log.Printf("Error scanning city score row: %v", err)
			continue
		}
		item.Scores.OutdoorsLeisure = math.Round(((item.Scores.Outdoors+item.Scores.LeisureCulture)/2.0)*100) / 100
		item.Links.CityItem.Href = fmt.Sprintf("%s/api/cities/geonameid:%d/", baseURL, item.GeonameID)
		items = append(items, item)
	}
	return items, nil
}

// CityScoresListHandler handles GET /api/cities/scores returning all cities with their lifestyle scores
func CityScoresListHandler(w http.ResponseWriter, r *http.Request) {
	if DB == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not connected")
		return
	}

	items, err := queryCitiesWithScores(getBaseURL(r))
	if err != nil {
		log.Printf("Error querying city scores list: %v", err)
		handleDBError(w, err, "Database error querying city scores")
		return
	}

	response := map[string]interface{}{
		"cities": items,
		"total":  len(items),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func parseWeightParam(r *http.Request, name string, defaultVal float64) float64 {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return defaultVal
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return defaultVal
	}
	if v < 1 {
		return 1
	}
	if v > 5 {
		return 5
	}
	return v
}

// MatchCitiesHandler handles GET /api/cities/match?cost_of_living=3&taxation=3&safety=5&...
func MatchCitiesHandler(w http.ResponseWriter, r *http.Request) {
	if DB == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not connected")
		return
	}

	wCost := parseWeightParam(r, "cost_of_living", 3)
	wTax := parseWeightParam(r, "taxation", 3)
	wSafety := parseWeightParam(r, "safety", 3)
	wHealth := parseWeightParam(r, "healthcare", 3)
	wOutdoors := parseWeightParam(r, "outdoors_leisure", 3)
	wEconomy := parseWeightParam(r, "economy", 3)
	wInternet := parseWeightParam(r, "internet_access", 3)

	limit := 10
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	items, err := queryCitiesWithScores(getBaseURL(r))
	if err != nil {
		log.Printf("Error querying cities for match: %v", err)
		handleDBError(w, err, "Database error matching cities")
		return
	}

	totalWeight := wCost + wTax + wSafety + wHealth + wOutdoors + wEconomy + wInternet

	for i := range items {
		s := items[i].Scores
		weighted := (s.CostOfLiving*wCost +
			s.Taxation*wTax +
			s.Safety*wSafety +
			s.Healthcare*wHealth +
			s.OutdoorsLeisure*wOutdoors +
			s.Economy*wEconomy +
			s.InternetAccess*wInternet) / totalWeight
		roundedScore := math.Round(weighted*100) / 100
		matchPct := math.Round(weighted*10*10) / 10
		items[i].WeightedScore = &roundedScore
		items[i].MatchPercentage = &matchPct
	}

	sort.Slice(items, func(i, j int) bool {
		if *items[i].WeightedScore != *items[j].WeightedScore {
			return *items[i].WeightedScore > *items[j].WeightedScore
		}
		if items[i].TeleportCityScore != items[j].TeleportCityScore {
			return items[i].TeleportCityScore > items[j].TeleportCityScore
		}
		return items[i].Name < items[j].Name
	})

	totalEvaluated := len(items)
	if len(items) > limit {
		items = items[:limit]
	}
	for i := range items {
		rank := i + 1
		items[i].Rank = &rank
	}

	response := map[string]interface{}{
		"matches":         items,
		"total_evaluated": totalEvaluated,
		"weights": map[string]float64{
			"cost_of_living":   wCost,
			"taxation":         wTax,
			"safety":           wSafety,
			"healthcare":       wHealth,
			"outdoors_leisure": wOutdoors,
			"economy":          wEconomy,
			"internet_access":  wInternet,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
