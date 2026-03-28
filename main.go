package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/spf13/cobra"
)

type ScrapedData struct {
	URL         string            `json:"url"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Links       []string          `json:"links"`
	Images      []string          `json:"images"`
	Metadata    map[string]string `json:"metadata"`
	Timestamp   time.Time         `json:"timestamp"`
	StatusCode  int               `json:"status_code"`
}

type Scraper struct {
	MaxWorkers   int
	RateLimit    time.Duration
	Timeout      time.Duration
	UserAgent    string
	OutputFormat string
	OutputFile   string
}

type Result struct {
	Data ScrapedData
	Err  error
}

func NewScraper() *Scraper {
	return &Scraper{
		MaxWorkers:   5,
		RateLimit:    time.Second,
		Timeout:      30 * time.Second,
		UserAgent:    "WebScraperGo/1.0 (+https://github.com/intruderfr/web-scraper-go)",
		OutputFormat: "json",
	}
}

func (s *Scraper) ScrapeURL(url string) (ScrapedData, error) {
	client := &http.Client{
		Timeout: s.Timeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ScrapedData{}, err
	}
	req.Header.Set("User-Agent", s.UserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return ScrapedData{}, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return ScrapedData{}, err
	}

	data := ScrapedData{
		URL:        url,
		Timestamp:  time.Now(),
		StatusCode: resp.StatusCode,
		Metadata:   make(map[string]string),
	}

	// Extract title
	data.Title = strings.TrimSpace(doc.Find("title").Text())

	// Extract description
	doc.Find("meta[name='description']").Each(func(i int, s *goquery.Selection) {
		if content, exists := s.Attr("content"); exists {
			data.Description = content
		}
	})

	// Extract links
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			data.Links = append(data.Links, href)
		}
	})

	// Extract images
	doc.Find("img[src]").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists {
			data.Images = append(data.Images, src)
		}
	})

	// Extract meta tags
	doc.Find("meta").Each(func(i int, s *goquery.Selection) {
		if name, exists := s.Attr("name"); exists {
			if content, exists := s.Attr("content"); exists {
				data.Metadata[name] = content
			}
		}
		if property, exists := s.Attr("property"); exists {
			if content, exists := s.Attr("content"); exists {
				data.Metadata[property] = content
			}
		}
	})

	return data, nil
}

func (s *Scraper) ScrapeURLs(urls []string) []Result {
	urlChan := make(chan string, len(urls))
	resultChan := make(chan Result, len(urls))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < s.MaxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for url := range urlChan {
				data, err := s.ScrapeURL(url)
				resultChan <- Result{Data: data, Err: err}
				time.Sleep(s.RateLimit)
			}
		}()
	}

	// Send URLs to workers
	go func() {
		for _, url := range urls {
			urlChan <- url
		}
		close(urlChan)
	}()

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var results []Result
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

func (s *Scraper) SaveResults(results []Result) error {
	if s.OutputFile == "" {
		s.OutputFile = fmt.Sprintf("scraped_data_%s", time.Now().Format("20060102_150405"))
	}

	switch s.OutputFormat {
	case "json":
		return s.saveAsJSON(results, s.OutputFile+".json")
	case "csv":
		return s.saveAsCSV(results, s.OutputFile+".csv")
	default:
		return fmt.Errorf("unsupported output format: %s", s.OutputFormat)
	}
}

func (s *Scraper) saveAsJSON(results []Result, filename string) error {
	var data []ScrapedData
	for _, result := range results {
		if result.Err == nil {
			data = append(data, result.Data)
		}
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (s *Scraper) saveAsCSV(results []Result, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{"URL", "Title", "Description", "Links Count", "Images Count", "Status Code", "Timestamp"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, result := range results {
		if result.Err == nil {
			record := []string{
				result.Data.URL,
				result.Data.Title,
				result.Data.Description,
				fmt.Sprintf("%d", len(result.Data.Links)),
				fmt.Sprintf("%d", len(result.Data.Images)),
				fmt.Sprintf("%d", result.Data.StatusCode),
				result.Data.Timestamp.Format(time.RFC3339),
			}
			if err := writer.Write(record); err != nil {
				return err
			}
		}
	}

	return nil
}

func main() {
	scraper := NewScraper()

	var rootCmd = &cobra.Command{
		Use:   "web-scraper [url1] [url2] ...",
		Short: "A fast, concurrent web scraper built in Go",
		Long: `WebScraper is a command-line tool for scraping web pages concurrently.
It extracts titles, descriptions, links, images, and metadata from multiple URLs
and exports the data to JSON or CSV format.`,
		Args: cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("🔄 Starting to scrape %d URLs...\n", len(args))
			fmt.Printf("⚙️  Workers: %d, Rate limit: %v, Timeout: %v\n", 
				scraper.MaxWorkers, scraper.RateLimit, scraper.Timeout)

			start := time.Now()
			results := scraper.ScrapeURLs(args)

			successCount := 0
			errorCount := 0
			for _, result := range results {
				if result.Err != nil {
					fmt.Printf("❌ Error scraping %s: %v\n", result.Data.URL, result.Err)
					errorCount++
				} else {
					fmt.Printf("✅ Successfully scraped: %s\n", result.Data.URL)
					successCount++
				}
			}

			if err := scraper.SaveResults(results); err != nil {
				log.Fatalf("Error saving results: %v", err)
			}

			duration := time.Since(start)
			outputFile := scraper.OutputFile
			if outputFile == "" {
				outputFile = fmt.Sprintf("scraped_data_%s", time.Now().Format("20060102_150405"))
			}
			outputFile += "." + scraper.OutputFormat

			fmt.Printf("\n📊 Scraping completed in %v\n", duration)
			fmt.Printf("📈 Success: %d, Errors: %d\n", successCount, errorCount)
			fmt.Printf("💾 Results saved to: %s\n", outputFile)
		},
	}

	rootCmd.Flags().IntVarP(&scraper.MaxWorkers, "workers", "w", 5, "Number of concurrent workers")
	rootCmd.Flags().DurationVarP(&scraper.RateLimit, "rate-limit", "r", time.Second, "Rate limit between requests")
	rootCmd.Flags().DurationVarP(&scraper.Timeout, "timeout", "t", 30*time.Second, "Request timeout")
	rootCmd.Flags().StringVarP(&scraper.UserAgent, "user-agent", "u", scraper.UserAgent, "User agent string")
	rootCmd.Flags().StringVarP(&scraper.OutputFormat, "format", "f", "json", "Output format (json, csv)")
	rootCmd.Flags().StringVarP(&scraper.OutputFile, "output", "o", "", "Output file name (without extension)")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}