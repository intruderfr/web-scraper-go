#!/bin/bash
# Basic usage examples for WebScraper Go

echo "🔍 WebScraper Go - Usage Examples"
echo "================================="

# Example 1: Single URL
echo "1️⃣ Scraping a single URL..."
./web-scraper https://example.com

echo ""

# Example 2: Multiple URLs with CSV output
echo "2️⃣ Scraping multiple URLs to CSV..."
./web-scraper -f csv -o example_results \
  https://example.com \
  https://httpbin.org/html

echo ""

# Example 3: Custom configuration
echo "3️⃣ Custom configuration (8 workers, 500ms rate limit)..."
./web-scraper \
  --workers 8 \
  --rate-limit 500ms \
  --timeout 60s \
  --format json \
  --output detailed_results \
  https://golang.org \
  https://github.com

echo ""

# Example 4: Batch processing from file
echo "4️⃣ Batch processing from URL file..."
cat sample_urls.txt | xargs ./web-scraper -f csv -o batch_results

echo ""
echo "✅ All examples completed! Check the output files."