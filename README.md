# WebScraper Go

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-blue)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen)](https://github.com/intruderfr/web-scraper-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/intruderfr/web-scraper-go)](https://goreportcard.com/report/github.com/intruderfr/web-scraper-go)

A fast, concurrent web scraper built in Go that extracts structured data from multiple URLs simultaneously. Perfect for developers who need to gather website information quickly and efficiently.

## ✨ Features

- **🚀 Concurrent Processing**: Scrape multiple URLs simultaneously with configurable worker pools
- **⚡ Rate Limiting**: Built-in rate limiting to respect target servers
- **📊 Multiple Export Formats**: Export data to JSON or CSV
- **🔍 Comprehensive Data Extraction**: 
  - Page titles and descriptions
  - All links and images
  - Meta tags and Open Graph data
  - Response status codes and timestamps
- **⚙️ Highly Configurable**: Customize workers, timeouts, user agents, and more
- **💪 Error Handling**: Robust error handling with detailed reporting
- **📱 Cross-Platform**: Works on Windows, macOS, and Linux

## 🚀 Quick Start

### Installation

```bash
# Download the latest release
go install github.com/intruderfr/web-scraper-go@latest

# Or build from source
git clone https://github.com/intruderfr/web-scraper-go.git
cd web-scraper-go
go build -o web-scraper main.go
```

### Basic Usage

```bash
# Scrape a single URL
./web-scraper https://example.com

# Scrape multiple URLs
./web-scraper https://example.com https://github.com https://stackoverflow.com

# Custom output format and file
./web-scraper -f csv -o my_results https://example.com

# Increase workers for faster scraping
./web-scraper -w 10 https://example.com https://github.com
```

## 📖 Usage Examples

### Basic Scraping

```bash
# Scrape with default settings (5 workers, JSON output)
./web-scraper https://example.com
```

### Advanced Configuration

```bash
# Custom configuration
./web-scraper \
  --workers 8 \
  --rate-limit 500ms \
  --timeout 60s \
  --format csv \
  --output results \
  --user-agent "MyBot/1.0" \
  https://site1.com https://site2.com
```

### Batch Processing

```bash
# Read URLs from file and scrape
cat urls.txt | xargs ./web-scraper -f csv -o batch_results
```

## ⚙️ Configuration Options

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--workers` | `-w` | `5` | Number of concurrent workers |
| `--rate-limit` | `-r` | `1s` | Time delay between requests |
| `--timeout` | `-t` | `30s` | HTTP request timeout |
| `--format` | `-f` | `json` | Output format (json, csv) |
| `--output` | `-o` | `scraped_data_TIMESTAMP` | Output filename (without extension) |
| `--user-agent` | `-u` | `WebScraperGo/1.0` | Custom User-Agent string |

## 📋 Output Format

### JSON Output
```json
[
  {
    "url": "https://example.com",
    "title": "Example Domain",
    "description": "This domain is for use in illustrative examples",
    "links": ["https://www.iana.org/domains/example"],
    "images": ["https://example.com/logo.png"],
    "metadata": {
      "viewport": "width=device-width, initial-scale=1",
      "og:title": "Example Domain"
    },
    "timestamp": "2026-03-28T07:30:00Z",
    "status_code": 200
  }
]
```

### CSV Output
```csv
URL,Title,Description,Links Count,Images Count,Status Code,Timestamp
https://example.com,Example Domain,This domain is for use...,5,2,200,2026-03-28T07:30:00Z
```

## 🛠️ Development

### Prerequisites

- Go 1.21 or higher
- Git

### Building from Source

```bash
# Clone the repository
git clone https://github.com/intruderfr/web-scraper-go.git
cd web-scraper-go

# Install dependencies
go mod tidy

# Build the binary
go build -o web-scraper main.go

# Run tests
go test ./...
```

### Project Structure

```
web-scraper-go/
├── main.go           # Main application code
├── go.mod           # Go module dependencies
├── go.sum           # Dependency checksums
├── README.md        # This file
├── LICENSE          # MIT license
└── examples/        # Usage examples
    └── sample_urls.txt
```

## 🔧 Technical Details

### Dependencies

- **[goquery](https://github.com/PuerkitoBio/goquery)**: jQuery-like DOM manipulation for Go
- **[cobra](https://github.com/spf13/cobra)**: Powerful CLI framework for Go

### Architecture

- **Concurrent Design**: Uses goroutine workers with channels for efficient parallel processing
- **Rate Limiting**: Implements configurable delays between requests to respect server limits
- **Error Resilience**: Continues processing other URLs even if some fail
- **Memory Efficient**: Streams data processing without loading entire responses into memory

## 📝 Use Cases

- **SEO Analysis**: Extract titles, descriptions, and meta tags from competitor sites
- **Link Building**: Discover and catalog links from resource pages
- **Content Research**: Gather information from multiple sources quickly
- **Site Monitoring**: Check multiple URLs for changes or issues
- **Data Collection**: Extract structured data from web pages for analysis

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔗 Links

- **Repository**: [https://github.com/intruderfr/web-scraper-go](https://github.com/intruderfr/web-scraper-go)
- **Issues**: [https://github.com/intruderfr/web-scraper-go/issues](https://github.com/intruderfr/web-scraper-go/issues)
- **Releases**: [https://github.com/intruderfr/web-scraper-go/releases](https://github.com/intruderfr/web-scraper-go/releases)

## 🎯 Roadmap

- [ ] HTML/CSS selector support for custom data extraction
- [ ] JavaScript rendering support for SPA scraping
- [ ] Database export options (PostgreSQL, MongoDB)
- [ ] Proxy support for large-scale scraping
- [ ] Docker containerization
- [ ] Web UI for configuration and monitoring

---

**Built with ❤️ by [Aslam Ahamed](https://github.com/intruderfr)**