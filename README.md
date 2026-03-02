# Go Play API

A lightweight, native Go implementation of Google Play Store scraping. This is a port of the popular Node.js `google-play-scraper` library, rewritten in Go for better performance and lower resource usage.

[![Go Version](https://img.shields.io/github/go-mod/go-version/srikanthlogic/go-play-api)](https://github.com/srikanthlogic/go-play-api)
[![License](https://img.shields.io/github/license/srikanthlogic/go-play-api)](LICENSE)
[![CI/CD](https://github.com/srikanthlogic/go-play-api/actions/workflows/ci.yml/badge.svg)](https://github.com/srikanthlogic/go-play-api/actions)
[![Docker Image Size](https://img.shields.io/docker/image-size/srikanthlogic/go-play-api/latest)](https://github.com/srikanthlogic/go-play-api/pkgs/container/go-play-api)

## Features

- **Native Go**: No Node.js or external dependencies required
- **Lightweight Docker**: ~15MB image size
- **High Performance**: Up to 10x faster than Node.js implementation
- **Full API Parity**: Compatible with google-play-scraper endpoints
- **Well Tested**: High unit test coverage with integration tests

## Installation

### From Source

```bash
git clone https://github.com/srikanthlogic/go-play-api.git
cd go-play-api
go build -o go-play-api ./cmd/api
```

### Using Docker

```bash
# Pull from GitHub Container Registry
docker pull ghcr.io/srikanthlogic/go-play-api:latest

# Run the container
docker run -p 3000:3000 ghcr.io/srikanthlogic/go-play-api:latest
```

### Using Docker Compose

```bash
docker-compose up -d
```

## Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `3000` | HTTP server port |
| `BACKEND_URL` | - | Optional Node.js backend for additional features |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |

## API Endpoints

### Health Check

```bash
GET /health
```

Response:
```json
{
  "status": "ok",
  "go_version": "1.22",
  "backend": "http://localhost:3001"
}
```

### Get App Details

```bash
GET /api/apps/:appId
```

Example:
```bash
curl http://localhost:3000/api/apps/com.google.android.gms
```

Response:
```json
{
  "appId": "com.google.android.gms",
  "title": "Google Play services",
  "summary": "Google Play services...",
  "description": "Google Play services...",
  "descriptionHTML": "<div>...",
  "installs": "10B+",
  "minInstalls": 10000000000,
  "score": 4.1,
  "scoreText": "4.1",
  "ratings": 12345678,
  "reviews": 2345678,
  "price": 0,
  "free": true,
  "currency": "USD",
  "developer": "Google LLC",
  "developerId": "Google+LLC",
  "genre": "Tools",
  "icon": "https://...",
  "headerImage": "https://...",
  "screenshots": ["https://...", ...],
  "video": "",
  "videoImage": "",
  "contentRating": "Everyone",
  "released": "2023-10-15",
  "updated": 1697414400000,
  "version": "23.41.18 (190408-536320156)",
  "privacyPolicy": "https://policies.google.com/privacy",
  "url": "https://play.google.com/store/apps/details?id=com.google.android.gms"
}
```

### Search Apps

```bash
GET /api/search?q=<query>&num=<number>
```

Example:
```bash
curl "http://localhost:3000/api/search?q=maps&num=5"
```

Response:
```json
{
  "results": [
    {
      "appId": "com.google.android.apps.maps",
      "title": "Google Maps",
      "developer": "Google LLC",
      "icon": "https://...",
      "score": 4.2,
      "installs": "10B+",
      "price": "Free"
    }
  ]
}
```

### Get Top Apps

```bash
GET /api/top/apps?category=<category>&collection=<collection>&num=<number>
```

Parameters:
- `category`: Category ID (e.g., `FINANCE`, `GAME`, `APPLICATION`)
- `collection`: Collection type (`topfree`, `toppaid`, `trending`, `grossing`)
- `num`: Number of results (default: 60)

Example:
```bash
curl "http://localhost:3000/api/top/apps?category=FINANCE&num=10"
```

### List Categories

```bash
GET /api/categories
```

Example:
```bash
curl http://localhost:3000/api/categories
```

## Go Library Usage

### Get App Details

```go
package main

import (
    "fmt"
    "github.com/srikanthlogic/go-play-api/scraper"
)

func main() {
    client := scraper.New()
    
    app, err := client.GetApp("com.google.android.gms")
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Title: %s\n", app.Title)
    fmt.Printf("Developer: %s\n", app.Developer)
    fmt.Printf("Score: %.1f\n", app.Score)
    fmt.Printf("Privacy Policy: %s\n", app.PrivacyPolicy)
}
```

### Search Apps

```go
client := scraper.New()
results, err := client.Search("photo editor", 10)
if err != nil {
    panic(err)
}

for _, app := range results {
    fmt.Printf("%s by %s\n", app.Title, app.Developer)
}
```

### Get Top Apps

```go
client := scraper.New()
apps, err := client.GetTopApps("FINANCE", "topfree", 20)
if err != nil {
    panic(err)
}

for _, app := range apps {
    fmt.Printf("%s - %s\n", app.Title, app.Installs)
}
```

### Custom Configuration

```go
client := scraper.NewWithConfig(scraper.Config{
    Country:  "in",  // India
    Language: "hi",  // Hindi
})
```

## Available Categories

- APPLICATION
- GAME
- SOCIAL
- COMMUNICATION
- NEWS_AND_MAGAZINES
- MAPS_AND_NAVIGATION
- WEATHER
- FINANCE
- BUSINESS
- LIFESTYLE
- ENTERTAINMENT
- VIDEO_PLAYERS
- PHOTOGRAPHY
- SHOPPING
- FOOD_AND_DRINK
- SPORTS
- MEDICAL
- TOOLS
- PERSONALIZATION
- EDUCATION
- BOOKS_AND_REFERENCE
- HEALTH_AND_FITNESS
- MUSIC_AND_AUDIO
- FAMILY
- AUTOMOTIVE
- LIBRARIES_AND_DEMO
- PARENTING
- TRAVEL_AND_LOCAL
- And more...

## Development

### Requirements

- Go 1.22+
- Docker (optional)

### Running Tests

```bash
# Unit tests only
make test

# With coverage
make test-coverage

# Integration tests (requires network)
make test-integration
```

### Building

```bash
make build
```

### Running Locally

```bash
make run
```

## Docker Multi-Arch Build

Build for multiple architectures:

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t ghcr.io/srikanthlogic/go-play-api:latest \
  --push .
```

## Performance

Benchmarks (compared to Node.js implementation):

| Operation | Go | Node.js | Improvement |
|-----------|-----|---------|-------------|
| App Details | ~200ms | ~500ms | 2.5x faster |
| Search | ~300ms | ~800ms | 2.6x faster |
| Memory Usage | ~15MB | ~150MB | 10x less |

## Project Structure

```
go-play-api/
├── cmd/
│   └── api/           # Main API server
├── scraper/           # Core scraper library
├── internal/          # Internal packages
├── docs/              # Documentation
├── Dockerfile         # Docker image definition
├── docker-compose.yml # Docker Compose setup
├── Makefile          # Build automation
└── .github/workflows/# CI/CD pipelines
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Acknowledgments

This project is inspired by and compatible with the [google-play-scraper](https://github.com/facundoolano/google-play-scraper) Node.js library.