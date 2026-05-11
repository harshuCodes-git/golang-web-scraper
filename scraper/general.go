package scraper

import (
	"context"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gocolly/colly/v2"
)

// Common data structure for general scraping
type GeneralData struct {
	URL             string   `json:"url"`
	Title           string   `json:"title"`
	MetaDescription string   `json:"meta_description,omitempty"`
	ContentPreview  string   `json:"content_preview,omitempty"`
	Links           []string `json:"links"`
}

// ScrapeFast uses Colly for static HTML
func ScrapeFast(targetURL string) (GeneralData, error) {
	data := GeneralData{
		URL:   targetURL,
		Links: []string{},
	}

	c := colly.NewCollector()

	c.OnHTML("title", func(e *colly.HTMLElement) {
		data.Title = strings.TrimSpace(e.Text)
	})

	c.OnHTML("meta[name='description']", func(e *colly.HTMLElement) {
		data.MetaDescription = e.Attr("content")
	})

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Attr("href")
		if link != "" && link != "#" {
			data.Links = append(data.Links, e.Request.AbsoluteURL(link))
		}
	})

	err := c.Visit(targetURL)
	return data, err
}

// ScrapeDeep uses chromedp for JS-heavy sites
func ScrapeDeep(targetURL string) (GeneralData, error) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var title, bodyText string
	var links []string

	err := chromedp.Run(ctx,
		chromedp.Navigate(targetURL),
		chromedp.WaitVisible(`body`, chromedp.ByQuery),
		chromedp.Title(&title),
		chromedp.Text(`body`, &bodyText, chromedp.ByQuery),
		chromedp.Evaluate(`Array.from(document.querySelectorAll('a')).map(a => a.href)`, &links),
	)

	if err != nil {
		return GeneralData{}, err
	}

	previewLength := 500
	if len(bodyText) < previewLength {
		previewLength = len(bodyText)
	}

	return GeneralData{
		URL:            targetURL,
		Title:          title,
		ContentPreview: bodyText[:previewLength] + "...",
		Links:          links,
	}, nil
}
