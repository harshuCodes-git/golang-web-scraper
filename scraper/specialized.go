package scraper

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gocolly/colly/v2"
)

type InstagramData struct {
	URL      string            `json:"url"`
	Username string            `json:"username"`
	Stats    map[string]string `json:"stats"`
	Bio      string            `json:"bio"`
}

type GitHubData struct {
	URL           string   `json:"url"`
	Username      string   `json:"username"`
	Repositories  string   `json:"repositories"`
	Followers     string   `json:"followers"`
	Contributions string   `json:"contributions_last_year"`
	TopRepos      []string `json:"top_repositories"`
}

type LinkedInData struct {
	URL      string `json:"url"`
	Name     string `json:"name"`
	Headline string `json:"headline"`
	About    string `json:"about"`
}

// ScrapeInstagram for IG profiles
func ScrapeInstagram(targetURL string) (InstagramData, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36"),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	var title, bio string
	var statsText []string

	err := chromedp.Run(ctx,
		chromedp.Navigate(targetURL),
		chromedp.Sleep(5*time.Second),
		chromedp.Title(&title),
		chromedp.Evaluate(`document.querySelector('header section div:last-child span') ? document.querySelector('header section div:last-child span').innerText : ""`, &bio),
		chromedp.Evaluate(`Array.from(document.querySelectorAll('header section ul li')).map(li => li.innerText)`, &statsText),
	)

	if err != nil {
		return InstagramData{}, err
	}

	statsMap := make(map[string]string)
	for i, s := range statsText {
		statsMap[fmt.Sprintf("stat_%d", i)] = s
	}

	username := strings.Split(title, " ")[0]

	return InstagramData{
		URL:      targetURL,
		Username: username,
		Stats:    statsMap,
		Bio:      bio,
	}, nil
}

// ScrapeGitHub for GitHub profiles
func ScrapeGitHub(targetURL string) (GitHubData, error) {
	data := GitHubData{
		URL:      targetURL,
		TopRepos: []string{},
	}

	c := colly.NewCollector()

	c.OnHTML(".p-nickname", func(e *colly.HTMLElement) {
		data.Username = strings.TrimSpace(e.Text)
	})

	c.OnHTML("a[href$='?tab=repositories'] .Counter", func(e *colly.HTMLElement) {
		data.Repositories = strings.TrimSpace(e.Text)
	})

	c.OnHTML("a[href$='?tab=followers'] .Counter, a[href$='?tab=followers'] span.text-bold", func(e *colly.HTMLElement) {
		data.Followers = strings.TrimSpace(e.Text)
	})

	c.OnHTML(".js-yearly-contributions h2", func(e *colly.HTMLElement) {
		text := strings.TrimSpace(e.Text)
		data.Contributions = text
	})

	c.OnHTML("span[itemprop='name']", func(e *colly.HTMLElement) {
		data.TopRepos = append(data.TopRepos, strings.TrimSpace(e.Text))
	})

	err := c.Visit(targetURL)
	return data, err
}

// ScrapeLinkedIn for LinkedIn profiles (Interactive Login support)
func ScrapeLinkedIn(targetURL string) (LinkedInData, error) {
	var (
		allocCtx    context.Context
		allocCancel context.CancelFunc
	)

	fmt.Println("\n🔍 Looking for your active LinkedIn session...")

	// 1. Try Remote Allocator
	remoteAllocCtx, remoteAllocCancel := chromedp.NewRemoteAllocator(context.Background(), "http://127.0.0.1:9222")
	
	// Probe remote browser
	probeCtx, probeCancel := chromedp.NewContext(remoteAllocCtx)
	probeCtx, _ = context.WithTimeout(probeCtx, 2*time.Second)
	
	if err := chromedp.Run(probeCtx, chromedp.Navigate("about:blank")); err == nil {
		fmt.Println("✅ Success: Connected to your open Chrome browser!")
		probeCancel()
		allocCtx = remoteAllocCtx
		allocCancel = remoteAllocCancel
	} else {
		probeCancel()
		remoteAllocCancel() // Clean up failed remote allocator

		fmt.Println("ℹ️  Note: No active debug Chrome found on port 9222.")
		fmt.Println("🚀 Using standalone session in 'linkedin_session' folder...")

		absPath, _ := filepath.Abs("linkedin_session")
		_ = os.MkdirAll(absPath, 0755)

		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", false),
			chromedp.UserDataDir(absPath),
			chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36"),
		)
		allocCtx, allocCancel = chromedp.NewExecAllocator(context.Background(), opts...)
	}

	// 2. Create Browser context
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	
	// 3. Create Timeout context
	timeoutCtx, timeoutCancel := context.WithTimeout(browserCtx, 10*time.Minute)

	// Clean up in reverse order
	defer func() {
		timeoutCancel()
		browserCancel()
		if allocCancel != nil {
			allocCancel()
		}
	}()

	var name, headline, about string
	var isLoggedIn bool

	checkLogin := func(c context.Context) bool {
		var exists bool
		_ = chromedp.Run(c,
			chromedp.Evaluate(`!!(document.querySelector('.global-nav__me') || document.querySelector('#global-nav'))`, &exists),
		)
		return exists
	}

	fmt.Println("⏳ Checking login status...")
	_ = chromedp.Run(timeoutCtx, chromedp.Navigate("https://www.linkedin.com/feed/"))
	isLoggedIn = checkLogin(timeoutCtx)

	if !isLoggedIn {
		fmt.Println("\n⚠️  Session not found. Navigating to login page...")
		_ = chromedp.Run(timeoutCtx, chromedp.Navigate("https://www.linkedin.com/login"))
		
		fmt.Println("👉 PLEASE LOG IN IN THE BROWSER WINDOW.")
		fmt.Println("⏳ The scraper will automatically resume once login is detected...")

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if checkLogin(timeoutCtx) {
					fmt.Println("✅ Login detected! Resuming...")
					goto scrape
				}
			case <-timeoutCtx.Done():
				return LinkedInData{}, fmt.Errorf("login timeout or cancelled")
			}
		}
	} else {
		fmt.Println("✅ Session active! Proceeding to profile...")
	}

scrape:
	fmt.Printf("🚀 Scraping profile: %s\n", targetURL)

	err := chromedp.Run(timeoutCtx,
		chromedp.Navigate(targetURL),
		chromedp.WaitVisible(`.pv-top-card, [main]`, chromedp.ByQuery),
		chromedp.Sleep(5*time.Second),
		chromedp.Evaluate(`(function() {
			const getName = () => {
				const el = document.querySelector('.text-heading-xlarge, h1, .pv-top-card--list li:first-child');
				return el ? el.innerText.trim() : "";
			};
			const getHeadline = () => {
				const el = document.querySelector('.text-body-medium, .pv-top-card-section__headline, .text-heading-medium');
				return el ? el.innerText.trim() : "";
			};
			const getAbout = () => {
				const selectors = [
					'#about ~ .display-flex span.white-space-pre',
					'#about ~ div .display-flex span',
					'.pv-about-section .inline-show-more-text',
					'#about + div + div span'
				];
				for (let s of selectors) {
					const el = document.querySelector(s);
					if (el && el.innerText.trim()) return el.innerText.trim();
				}
				const section = Array.from(document.querySelectorAll('section')).find(s => s.textContent.includes("About"));
				if (section) {
					const span = section.querySelector('.inline-show-more-text');
					if (span) return span.innerText.trim();
				}
				return "";
			};

			return {
				name: getName(),
				headline: getHeadline(),
				about: getAbout()
			};
		})()`, &struct {
			Name     *string `json:"name"`
			Headline *string `json:"headline"`
			About    *string `json:"about"`
		}{&name, &headline, &about}),
	)

	if err != nil {
		return LinkedInData{}, fmt.Errorf("scraping failed: %v", err)
	}

	return LinkedInData{
		URL:      targetURL,
		Name:     name,
		Headline: headline,
		About:    about,
	}, nil
}
