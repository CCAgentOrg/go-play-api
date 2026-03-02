package scraper

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Constants
const (
	BaseURL            = "https://play.google.com"
	DefaultCountry     = "us"
	DefaultLang        = "en"
	UserAgent          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	MaxResultsPerFetch = 120
)

// Collection map
var Collection = map[string]string{
	"topfree":  "topselling_free",
	"toppaid":  "topselling_paid",
	"trending": "topselling_new_free",
	"grossing": "topselling_grossing",
}

// Errors
var (
	ErrAppNotFound   = errors.New("app not found")
	ErrInvalidAppID  = errors.New("invalid app ID")
	ErrRequestFailed = errors.New("request failed")
	ErrParseFailed   = errors.New("failed to parse response")
)

// Config holds scraper configuration
type Config struct {
	Country    string
	Language   string
	HTTPClient *http.Client
}

// App represents a Google Play Store application
type App struct {
	AppID             string   `json:"appId"`
	Title             string   `json:"title"`
	Summary           string   `json:"summary"`
	Description       string   `json:"description"`
	DescriptionHTML   string   `json:"descriptionHTML"`
	Installs          string   `json:"installs"`
	MinInstalls       int64    `json:"minInstalls"`
	Score             float64  `json:"score"`
	ScoreText         string   `json:"scoreText"`
	Ratings           int64    `json:"ratings"`
	Reviews           int64    `json:"reviews"`
	Price             float64  `json:"price"`
	Free              bool     `json:"free"`
	Currency          string   `json:"currency"`
	Developer         string   `json:"developer"`
	DeveloperID       string   `json:"developerId"`
	PrivacyPolicy     string   `json:"privacyPolicy"`
	Genre             string   `json:"genre"`
	Icon              string   `json:"icon"`
	HeaderImage       string   `json:"headerImage"`
	Screenshots       []string `json:"screenshots"`
	Video             string   `json:"video"`
	ContentRating     string   `json:"contentRating"`
	Released          string   `json:"released"`
	Updated           int64    `json:"updated"`
	Version           string   `json:"version"`
	RecentChanges     string   `json:"recentChanges"`
	URL               string   `json:"url"`
	Available         bool     `json:"available"`
	OffersIAP         bool     `json:"offersIAP"`
	AndroidVersion    string   `json:"androidVersion"`
}

// Client for Google Play Scraper
type Client struct {
	httpClient *http.Client
	country    string
	language   string
}

// New creates a new scraper client
func New() *Client {
	return NewWithConfig(Config{})
}

// NewWithConfig creates a new scraper client with custom config
func NewWithConfig(cfg Config) *Client {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}

	country := cfg.Country
	if country == "" {
		country = DefaultCountry
	}
	language := cfg.Language
	if language == "" {
		language = DefaultLang
	}

	return &Client{
		httpClient: client,
		country:    country,
		language:   language,
	}
}

// GetApp fetches app details by ID
func (c *Client) GetApp(appID string) (*App, error) {
	if appID == "" {
		return nil, ErrInvalidAppID
	}

	URL := fmt.Sprintf("%s/store/apps/details?id=%s&hl=%s&gl=%s",
		BaseURL, url.QueryEscape(appID), c.language, c.country)

	req, err := http.NewRequest("GET", URL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}

	req.Header.Set("User-Agent", UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, ErrAppNotFound
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w: HTTP %d", ErrRequestFailed, resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseFailed, err)
	}

	return c.parseAppDetails(doc, appID, URL)
}

func (c *Client) parseAppDetails(doc *goquery.Document, appID, URL string) (*App, error) {
	app := &App{
		AppID:     appID,
		URL:       URL,
		Available: true,
		Free:      true,
	}

	// Title
	app.Title = strings.TrimSpace(doc.Find("h1 span").First().Text())

	// Summary
	app.Summary = strings.TrimSpace(doc.Find("div[data眼底tml-description]").First().Text())

	// Description HTML
	if descHTML, exists := doc.Find("div[data眼底tml-description]").First().Attr("data眼底tml-description"); exists {
		app.DescriptionHTML = descHTML
		app.Description = stripTags(descHTML)
	}

	// Developer
	app.Developer = strings.TrimSpace(doc.Find("a[href*='?id=']").First().Text())

	// Score
	if scoreText := doc.Find("div.fiyQjd").First().Text(); scoreText != "" {
		scoreText = strings.TrimSpace(scoreText)
		app.ScoreText = scoreText
		app.Score, _ = strconv.ParseFloat(scoreText, 64)
	}

	// Ratings
	if ratingsText := doc.Find("span.yiPHqd span").First().Text(); ratingsText != "" {
		ratingsText = strings.ReplaceAll(ratingsText, ",", "")
		ratingsText = strings.ReplaceAll(ratingsText, ".", "")
		app.Ratings, _ = strconv.ParseInt(ratingsText, 10, 64)
	}

	// Installs
	if installs := doc.Find("span.hQbMbf").First().Text(); installs != "" {
		app.Installs = strings.TrimSpace(installs)
		app.MinInstalls = parseInstalls(installs)
	}

	// Price
	if priceText := doc.Find("span.USEkAd").First().Text(); priceText != "" {
		if strings.Contains(priceText, "Free") || priceText == "" {
			app.Free = true
			app.Price = 0
		} else {
			app.Free = false
			priceText = strings.TrimPrefix(priceText, "$")
			priceText = strings.ReplaceAll(priceText, ",", "")
			app.Price, _ = strconv.ParseFloat(priceText, 64)
		}
	}

	// Icon
	if icon, exists := doc.Find("img.T75of").First().Attr("src"); exists {
		app.Icon = icon
	}

	// Header Image
	if header, exists := doc.Find("img.QspMve").First().Attr("src"); exists {
		app.HeaderImage = header
	}

	// Screenshots
	doc.Find("img.T75of.QspMve").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists && src != "" {
			app.Screenshots = append(app.Screenshots, src)
		}
	})

	// Privacy Policy
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists && strings.Contains(href, "privacy") {
			app.PrivacyPolicy = href
		}
	})

	// Genre
	app.Genre = strings.TrimSpace(doc.Find("a[href*='/store/apps/category/']").First().Text())

	// Version
	app.Version = strings.TrimSpace(doc.Find("span.htlgb").First().Text())

	// Content Rating
	app.ContentRating = strings.TrimSpace(doc.Find("div.b8c3R").First().Text())

	return app, nil
}

// SearchResult represents a search result
type SearchResult struct {
	AppID     string  `json:"appId"`
	Title     string  `json:"title"`
	Developer string  `json:"developer"`
	Icon      string  `json:"icon"`
	Score     float64 `json:"score"`
	Installs  string  `json:"installs"`
	URL       string  `json:"url"`
}

// Search searches for apps
func (c *Client) Search(query string, numResults int) ([]SearchResult, error) {
	if query == "" {
		return nil, errors.New("search query cannot be empty")
	}
	if numResults <= 0 {
		numResults = 20
	}

	URL := fmt.Sprintf("%s/store/search?q=%s&c=apps&hl=%s&gl=%s",
		BaseURL, url.QueryEscape(query), c.language, c.country)

	req, err := http.NewRequest("GET", URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	doc.Find("div.VfPpkd-aGsRMb").Each(func(i int, s *goquery.Selection) {
		if i >= numResults {
			return
		}

		result := SearchResult{}
		link, _ := s.Find("a").First().Attr("href")
		if link != "" {
			if id := extractAppID(link); id != "" {
				result.AppID = id
				result.URL = BaseURL + "/store/apps/details?id=" + id
			}
		}

		result.Title = strings.TrimSpace(s.Find("div.Si6a0Z").First().Text())
		if result.Title == "" {
			result.Title = strings.TrimSpace(s.Find("div.WpDbMd").First().Text())
		}
		result.Developer = strings.TrimSpace(s.Find("div.b8cSJ").First().Text())
		if icon, exists := s.Find("img").First().Attr("src"); exists {
			result.Icon = icon
		}
		if score := s.Find("div.L9i4c").First().Text(); score != "" {
			result.Score, _ = strconv.ParseFloat(score, 64)
		}
		result.Installs = strings.TrimSpace(s.Find("div.hAyfc").First().Text())

		if result.Title != "" {
			results = append(results, result)
		}
	})

	return results, nil
}

// AppListEntry for top apps
type AppListEntry struct {
	AppID     string  `json:"appId"`
	Title     string  `json:"title"`
	Developer string  `json:"developer"`
	Icon      string  `json:"icon"`
	Score     float64 `json:"score"`
	Installs  string  `json:"installs"`
	URL       string  `json:"url"`
}

// GetTopApps returns top apps in a category
func (c *Client) GetTopApps(category, collection string, numResults int) ([]AppListEntry, error) {
	if numResults <= 0 {
		numResults = 60
	}

	coll := Collection[strings.ToLower(collection)]
	if coll == "" {
		coll = "topselling_free"
	}

	URL := fmt.Sprintf("%s/store/apps/category/%s?c=apps&hl=%s&gl=%s",
		BaseURL, category, c.language, c.country)

	req, err := http.NewRequest("GET", URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var apps []AppListEntry
	doc.Find("div.VfPpkd-aGsRMb").Each(func(i int, s *goquery.Selection) {
		if i >= numResults {
			return
		}

		entry := AppListEntry{}
		link, _ := s.Find("a").First().Attr("href")
		if link != "" {
			entry.URL = BaseURL + link
			if id := extractAppID(link); id != "" {
				entry.AppID = id
			}
		}

		entry.Title = strings.TrimSpace(s.Find("div.Si6a0Z").First().Text())
		if entry.Title == "" {
			entry.Title = strings.TrimSpace(s.Find("div.WpDbMd").First().Text())
		}
		entry.Developer = strings.TrimSpace(s.Find("div.b8cSJ").First().Text())
		if icon, exists := s.Find("img").First().Attr("src"); exists {
			entry.Icon = icon
		}
		if score := s.Find("div.L9i4c").First().Text(); score != "" {
			entry.Score, _ = strconv.ParseFloat(score, 64)
		}

		if entry.Title != "" {
			apps = append(apps, entry)
		}
	})

	return apps, nil
}

// Category represents a Play Store category
type Category struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// GetCategories returns all available categories
func (c *Client) GetCategories() []Category {
	return []Category{
		{Name: "Applications", ID: "APPLICATION"},
		{Name: "Games", ID: "GAME"},
		{Name: "Finance", ID: "FINANCE"},
		{Name: "Social", ID: "SOCIAL"},
		{Name: "Communication", ID: "COMMUNICATION"},
		{Name: "News & Magazines", ID: "NEWS_AND_MAGAZINES"},
		{Name: "Weather", ID: "WEATHER"},
		{Name: "Business", ID: "BUSINESS"},
		{Name: "Lifestyle", ID: "LIFESTYLE"},
		{Name: "Entertainment", ID: "ENTERTAINMENT"},
		{Name: "Photography", ID: "PHOTOGRAPHY"},
		{Name: "Shopping", ID: "SHOPPING"},
		{Name: "Sports", ID: "SPORTS"},
		{Name: "Medical", ID: "MEDICAL"},
		{Name: "Tools", ID: "TOOLS"},
		{Name: "Personalization", ID: "PERSONALIZATION"},
		{Name: "Education", ID: "EDUCATION"},
		{Name: "Health & Fitness", ID: "HEALTH_AND_FITNESS"},
		{Name: "Family", ID: "FAMILY"},
		{Name: "Travel & Local", ID: "TRAVEL_AND_LOCAL"},
	}
}

// Helper functions

func stripTags(html string) string {
	re := regexp.MustCompile("<[^>]*>")
	return re.ReplaceAllString(html, "")
}

func extractAppID(URL string) string {
	re := regexp.MustCompile(`[?&]id=([^&]+)`)
	matches := re.FindStringSubmatch(URL)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func parseInstalls(s string) int64 {
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, "+", "")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ToLower(s)

	multiplier := int64(1)
	if strings.HasSuffix(s, "m") {
		multiplier = 1000000
		s = strings.TrimSuffix(s, "m")
	} else if strings.HasSuffix(s, "k") {
		multiplier = 1000
		s = strings.TrimSuffix(s, "k")
	}

	n, _ := strconv.ParseInt(s, 10, 64)
	return n * multiplier
}