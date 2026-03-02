package scraper

import (
	"net/http"
	"os"
	"testing"
)

// TestExtractAppID tests the extractAppID helper
func TestExtractAppID(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{"Standard URL", "https://play.google.com/store/apps/details?id=com.google.android.gms&hl=en", "com.google.android.gms"},
		{"URL with params", "https://play.google.com/store/apps/details?id=com.example.app&gl=us&hl=en", "com.example.app"},
		{"Invalid URL", "https://example.com", ""},
		{"Empty URL", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractAppID(tt.url)
			if result != tt.expected {
				t.Errorf("extractAppID(%q) = %q, want %q", tt.url, result, tt.expected)
			}
		})
	}
}

// TestParseInstalls tests the parseInstalls helper
func TestParseInstalls(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int64
	}{
		{"Simple", "100", 100},
		{"With comma", "1,000", 1000},
		{"K suffix", "10K", 10000},
		{"M suffix", "1M", 1000000},
		{"With plus", "100+", 100},
		{"Invalid", "abc", 0},
		{"Empty", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseInstalls(tt.input)
			if result != tt.expected {
				t.Errorf("parseInstalls(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// TestStripTags tests HTML tag stripping
func TestStripTags(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Simple tags", "<p>Hello</p>", "Hello"},
		{"No tags", "Plain text", "Plain text"},
		{"Empty", "", ""},
		{"Complex", "<div><p>Test <b>123</b></p></div>", "Test 123"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stripTags(tt.input)
			if result != tt.expected {
				t.Errorf("stripTags(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// TestCollectionMap tests the collection map
func TestCollectionMap(t *testing.T) {
	if Collection["topfree"] != "topselling_free" {
		t.Error("topfree mapping incorrect")
	}
	if Collection["toppaid"] != "topselling_paid" {
		t.Error("toppaid mapping incorrect")
	}
	if Collection["grossing"] != "topselling_grossing" {
		t.Error("grossing mapping incorrect")
	}
}

// TestNew tests client creation
func TestNew(t *testing.T) {
	client := New()
	if client == nil {
		t.Fatal("New() returned nil")
	}
	if client.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
	if client.country != DefaultCountry {
		t.Errorf("country = %q, want %q", client.country, DefaultCountry)
	}
}

// TestNewWithConfig tests custom config
func TestNewWithConfig(t *testing.T) {
	cfg := Config{
		Country:  "in",
		Language: "hi",
	}
	client := NewWithConfig(cfg)
	if client.country != "in" {
		t.Errorf("country = %q, want %q", client.country, "in")
	}
	if client.language != "hi" {
		t.Errorf("language = %q, want %q", client.language, "hi")
	}
}

// TestNewWithCustomHTTPClient tests custom HTTP client
func TestNewWithCustomHTTPClient(t *testing.T) {
	customClient := &http.Client{}
	cfg := Config{
		HTTPClient: customClient,
	}
	client := NewWithConfig(cfg)
	if client.httpClient != customClient {
		t.Error("httpClient should be the custom client")
	}
}

// TestConstants tests constant values
func TestConstants(t *testing.T) {
	if BaseURL != "https://play.google.com" {
		t.Errorf("BaseURL = %q", BaseURL)
	}
	if DefaultCountry != "us" {
		t.Errorf("DefaultCountry = %q", DefaultCountry)
	}
	if DefaultLang != "en" {
		t.Errorf("DefaultLang = %q", DefaultLang)
	}
}

// TestErrors tests error values
func TestErrors(t *testing.T) {
	if ErrAppNotFound == nil {
		t.Error("ErrAppNotFound should not be nil")
	}
	if ErrInvalidAppID == nil {
		t.Error("ErrInvalidAppID should not be nil")
	}
	if ErrRequestFailed == nil {
		t.Error("ErrRequestFailed should not be nil")
	}
}

// TestGetCategories tests category listing
func TestGetCategories(t *testing.T) {
	client := New()
	categories := client.GetCategories()
	if len(categories) == 0 {
		t.Error("GetCategories() should return categories")
	}
	// Check for finance category
	found := false
	for _, c := range categories {
		if c.ID == "FINANCE" {
			found = true
			break
		}
	}
	if !found {
		t.Error("FINANCE category should be present")
	}
}

// TestAppFields tests App struct
func TestAppFields(t *testing.T) {
	app := App{
		AppID:   "com.test.app",
		Title:   "Test App",
		Free:    true,
		Price:   0,
		Score:   4.5,
		Ratings: 1000,
	}

	if app.AppID != "com.test.app" {
		t.Errorf("AppID = %q", app.AppID)
	}
	if app.Title != "Test App" {
		t.Errorf("Title = %q", app.Title)
	}
	if !app.Free {
		t.Error("Free should be true")
	}
	if app.Score != 4.5 {
		t.Errorf("Score = %f", app.Score)
	}
}

// TestSearchResultFields tests SearchResult struct
func TestSearchResultFields(t *testing.T) {
	result := SearchResult{
		AppID:     "com.example.app",
		Title:     "Example App",
		Developer: "Example Dev",
		Score:     4.0,
	}

	if result.AppID != "com.example.app" {
		t.Errorf("AppID = %q", result.AppID)
	}
	if result.Title != "Example App" {
		t.Errorf("Title = %q", result.Title)
	}
	if result.Developer != "Example Dev" {
		t.Errorf("Developer = %q", result.Developer)
	}
}

// Integration tests - only run if explicitly enabled
func TestGetAppIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") == "" {
		t.Skip("Set RUN_INTEGRATION_TESTS=1 to run")
	}

	client := New()
	app, err := client.GetApp("com.google.android.gms")
	if err != nil {
		t.Skipf("Play Store not accessible: %v", err)
	}

	if app == nil {
		t.Fatal("App should not be nil")
	}
	if app.Title == "" {
		t.Error("Title should not be empty")
	}
	if app.AppID != "com.google.android.gms" {
		t.Errorf("AppID = %q, want %q", app.AppID, "com.google.android.gms")
	}
}

func TestSearchIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") == "" {
		t.Skip("Set RUN_INTEGRATION_TESTS=1 to run")
	}

	client := New()
	results, err := client.Search("maps", 5)
	if err != nil {
		t.Skipf("Play Store not accessible: %v", err)
	}

	if len(results) == 0 {
		t.Error("Search results should not be empty")
	}

	for _, r := range results {
		if r.AppID == "" {
			t.Error("AppID should not be empty in results")
		}
		if r.Title == "" {
			t.Error("Title should not be empty in results")
		}
	}
}

// Benchmarks

func BenchmarkExtractAppID(b *testing.B) {
	URL := "https://play.google.com/store/apps/details?id=com.google.android.gms&hl=en"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		extractAppID(URL)
	}
}

func BenchmarkParseInstalls(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseInstalls("1,000,000+")
	}
}

func BenchmarkStripTags(b *testing.B) {
	html := "<div class=\"test\"><p>Hello <b>World</b></p></div>"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stripTags(html)
	}
}