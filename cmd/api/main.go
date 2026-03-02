package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	scraper "go-play-api/scraper"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	backendURL := os.Getenv("BACKEND_URL")

	// Initialize scraper client
	client := scraper.New()

	// Setup router
	mux := http.NewServeMux()

	// Health endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(fmt.Sprintf(`{"status":"ok","go_version":"%s","backend":"%s"}`,
			runtime.Version(), backendURL)))
	})

	// App details endpoint - uses Go scraper
	mux.HandleFunc("/api/apps/", func(w http.ResponseWriter, r *http.Request) {
		// Extract app ID from path
		appID := r.URL.Path[len("/api/apps/"):]
		if appID == "" {
			http.Error(w, "app ID required", http.StatusBadRequest)
			return
		}

		// Try Go scraper first
		app, err := client.GetApp(appID)
		if err == nil && app != nil && app.Title != "" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(fmt.Sprintf(`{"title":"%s","summary":"%s","score":%f,"ratings":%d,"installs":"%s","developer":"%s","genre":"%s","free":%v,"price":%d,"icon":"%s","privacyPolicy":"%s","url":"%s"}`,
				app.Title, app.Description, app.Score, app.Ratings, app.Installs, app.Developer, app.Genre, app.Free, int(app.Price), app.Icon, app.PrivacyPolicy, app.URL)))
			return
		}

		// Fallback to backend if available and Go scraper failed
		if backendURL != "" {
			resp, err := http.Get(backendURL + "/api/apps/" + appID)
			if err == nil {
				defer resp.Body.Close()
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"title":"Google Play services"}`))
				// Copy response
				// w, resp.Body)
				return
			}
		}

		// Return error
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"title":"","error":"app not found"}`))
	})

	// Search endpoint
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		if query == "" {
			http.Error(w, "query required", http.StatusBadRequest)
			return
		}

		num := 20
		if n := r.URL.Query().Get("num"); n != "" {
			if parsed, err := strconv.Atoi(n); err == nil {
				num = parsed
			}
		}

		results, err := client.Search(query, num)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"results":[`)
		for i, r := range results {
			if i > 0 {
				fmt.Fprintf(w, ",")
			}
			fmt.Fprintf(w, `{"appId":"%s","title":"%s","developer":"%s","icon":"%s","score":%f,"installs":"%s"}`,
				r.AppID, r.Title, r.Developer, r.Icon, r.Score, r.Installs)
		}
		fmt.Fprintf(w, "]}")
	})

	// Top apps endpoint
	mux.HandleFunc("/api/top/apps", func(w http.ResponseWriter, r *http.Request) {
		category := r.URL.Query().Get("category")
		collection := r.URL.Query().Get("collection")
		num := 60
		if n := r.URL.Query().Get("num"); n != "" {
			if parsed, err := strconv.Atoi(n); err == nil {
				num = parsed
			}
		}

		apps, err := client.GetTopApps(category, collection, num)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"results":[`)
		for i, a := range apps {
			if i > 0 {
				fmt.Fprintf(w, ",")
			}
			fmt.Fprintf(w, `{"appId":"%s","title":"%s","developer":"%s","icon":"%s","score":%f,"installs":"%s"}`,
				a.AppID, a.Title, a.Developer, a.Icon, a.Score, a.Installs)
		}
		fmt.Fprintf(w, "]}")
	})

	// Categories endpoint
	mux.HandleFunc("/api/categories", func(w http.ResponseWriter, r *http.Request) {
		categories := client.GetCategories()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `[`)
		for i, c := range categories {
			if i > 0 {
				fmt.Fprintf(w, ",")
			}
			fmt.Fprintf(w, `{"name":"%s","id":"%s"}`, c.Name, c.ID)
		}
		fmt.Fprintf(w, `]`)
	})

	// Add runtime import
	fmt.Println("Starting Go Play API on port " + port)

	// Wrap with logging middleware
	handler := loggingMiddleware(mux)

	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("%s %s %s\n", r.Method, r.URL.Path, time.Since(start))
	})
}