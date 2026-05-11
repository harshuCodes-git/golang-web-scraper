# golang-web-scraper

A multi-platform web scraper built in Go. Supports scraping Instagram, GitHub, LinkedIn, and general websites with CSV export.

## Features

- **Instagram** - Scrape profile data and posts
- **GitHub** - Scrape repository and profile information
- **LinkedIn** - Automated session login via ChromeDP, then scrape profile data
- **General** - Deep scrape any website for links, images, and metadata
- **CSV Export** - All scraped data saved to structured CSV files

## Usage

Run the scraper:

```bash
go run main.go
```

Or use the compiled binary:

```bash
./scraper.exe
```

Follow the interactive menu to select a platform and enter a target URL.

## Tech Stack

- [Colly](https://github.com/gocolly/colly) - Fast HTTP scraping framework
- [ChromeDP](https://github.com/chromedp/chromedp) - Headless Chrome automation (LinkedIn)
- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Project Structure

```
├── main.go              # Entry point & interactive CLI
├── scraper/
│   ├── general.go       # General/deep scraping logic
│   └── specialized.go   # Platform-specific scrapers (Instagram, GitHub, LinkedIn)
├── exporter/
│   └── csv.go           # CSV export logic
├── linkedin_session/    # ChromeDP session data for LinkedIn
└── output/              # Exported CSV files
```