package main

import (
	"bufio"
	"fmt"
	"golang-web-scraper/exporter"
	"golang-web-scraper/scraper"
	"os"
	"strings"

	"github.com/fatih/color"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	green := color.New(color.FgGreen).Add(color.Bold)
	yellow := color.New(color.FgYellow)
	white := color.New(color.FgWhite)

	for {
		// Clear screen (optional, but let's stick to the flow)
		fmt.Print("\033[H\033[2J")

		// ASCII Art Header
		green.Print(`
   _____  ____            __          ________ ____              _____  _____ _____            _____  ______ _____  
  / ____|/ __ \           \ \        / /  ____|  _ \            / ____|/ ____|  __ \     /\   |  __ \|  ____|  __ \ 
 | |  __| |  | |  ______   \ \  /\  / /| |__  | |_) |  ______  | (___ | |    | |__) |   /  \  | |__) | |__  | |__) |
 | | |_ | |  | | |______|   \ \/  \/ / |  __| |  _ <  |______|  \___ \| |    |  _  /   / /\ \ |  ___/|  __| |  _  / 
 | |__| | |__| |             \  /\  /  | |____| |_) |           ____) | |____| | \ \  / ____ \| |    | |____| | \ \ 
  \_____|\____/               \/  \/   |______|____/           |_____/ \_____|_|  \_\/_/    \_\_|    |______|_|  \_\
                                                                                                                    
                                                                                                                    
                                                                                                            
                                                                                                
`)

		white.Println("Simple and Fast Web Scraper written in Go")
		fmt.Println("==========================================================================")

		// Platform Menu
		fmt.Printf("📋 ")
		green.Println("Choose a platform to scrape:")
		green.Println("  [1] Instagram")
		green.Println("  [2] Github")
		green.Println("  [3] Linkedin")
		green.Println("  [4] Others")
		fmt.Println("==========================================================================")

		// Option Selection
		fmt.Printf("⚙️  ")
		white.Print("Enter the number to select an option: ")
		option, _ := reader.ReadString('\n')
		option = strings.TrimSpace(option)

		platform := ""
		switch option {
		case "1":
			platform = "Instagram"
		case "2":
			platform = "Github"
		case "3":
			platform = "Linkedin"
		case "4":
			platform = "Others"
		default:
			fmt.Println("Invalid option. Restarting...")
			continue
		}

		fmt.Println()
		fmt.Printf("ℹ️  ")
		green.Printf("You selected: ")
		white.Println(platform)

		var targetURL string
		var csvPath string
		var err error
		var urlInput string

		// Special flow for LinkedIn: Login first, then ask for URL
		if option == "3" {
			fmt.Println("🚀 Initializing LinkedIn session...")
			_, err = scraper.ScrapeLinkedIn("https://www.linkedin.com/feed/")
			if err != nil {
				color.Red("❌ LinkedIn Login/Session failed: %v", err)
				goto restart
			}
			fmt.Println("✅ LinkedIn Session Ready!")
		}

		// Target Website
		fmt.Printf("🌍 ")
		green.Print("Target Website: ")
		yellow.Print("https://")
		urlInput, _ = reader.ReadString('\n')
		urlInput = strings.TrimSpace(urlInput)

		targetURL = urlInput
		if !strings.HasPrefix(urlInput, "http://") && !strings.HasPrefix(urlInput, "https://") {
			targetURL = "https://" + urlInput
		}

		fmt.Printf("🚀 ")
		green.Println("Starting scraper....")

		switch option {
		case "1":
			data, e := scraper.ScrapeInstagram(targetURL)
			if e == nil {
				csvPath, err = exporter.SaveInstagramToCSV(data)
			} else {
				err = e
			}
		case "2":
			data, e := scraper.ScrapeGitHub(targetURL)
			if e == nil {
				csvPath, err = exporter.SaveGitHubToCSV(data)
			} else {
				err = e
			}
		case "3":
			// Now we scrape the actual target
			data, e := scraper.ScrapeLinkedIn(targetURL)
			if e == nil {
				csvPath, err = exporter.SaveLinkedInToCSV(data)
			} else {
				err = e
			}
		case "4":
			data, e := scraper.ScrapeDeep(targetURL)
			if e == nil {
				csvPath, err = exporter.SaveGeneralToCSV(data)
			} else {
				err = e
			}
		}

		if err != nil {
			color.Red("❌ Error during scraping: %v", err)
		} else {
			fmt.Printf("✅ ")
			green.Println("Scraping completed successfully!")
			fmt.Printf("💾 ")
			green.Print("Data saved to: ")
			white.Println(csvPath)
		}

		fmt.Println("==========================================================================")
	restart:
		fmt.Printf("⭐ ")
		white.Print("Do you want to scrape another website? ")
		yellow.Print("(y/n): ")
		again, _ := reader.ReadString('\n')
		again = strings.TrimSpace(strings.ToLower(again))
		if again != "y" {
			fmt.Println("Goodbye!")
			break
		}
	}
}
