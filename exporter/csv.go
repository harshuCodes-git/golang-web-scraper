package exporter

import (
	"encoding/csv"
	"golang-web-scraper/scraper"
	"os"
	"path/filepath"
	"strings"
)

func ensureOutputDir() error {
	if _, err := os.Stat("output"); os.IsNotExist(err) {
		return os.Mkdir("output", 0755)
	}
	return nil
}

func SaveInstagramToCSV(data scraper.InstagramData) (string, error) {
	if err := ensureOutputDir(); err != nil {
		return "", err
	}
	fileName := "instagram_data.csv"
	path := filepath.Join("output", fileName)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Field", "Value"})
	writer.Write([]string{"URL", data.URL})
	writer.Write([]string{"Username", data.Username})
	writer.Write([]string{"Bio", data.Bio})
	for k, v := range data.Stats {
		writer.Write([]string{k, v})
	}

	return path, nil
}

func SaveGitHubToCSV(data scraper.GitHubData) (string, error) {
	if err := ensureOutputDir(); err != nil {
		return "", err
	}
	fileName := "github_data.csv"
	path := filepath.Join("output", fileName)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Field", "Value"})
	writer.Write([]string{"URL", data.URL})
	writer.Write([]string{"Username", data.Username})
	writer.Write([]string{"Repositories", data.Repositories})
	writer.Write([]string{"Followers", data.Followers})
	writer.Write([]string{"Contributions", data.Contributions})
	writer.Write([]string{"Top Repositories", strings.Join(data.TopRepos, "; ")})

	return path, nil
}

func SaveLinkedInToCSV(data scraper.LinkedInData) (string, error) {
	if err := ensureOutputDir(); err != nil {
		return "", err
	}
	fileName := "linkedin_data.csv"
	path := filepath.Join("output", fileName)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Field", "Value"})
	writer.Write([]string{"URL", data.URL})
	writer.Write([]string{"Name", data.Name})
	writer.Write([]string{"Headline", data.Headline})
	writer.Write([]string{"About", data.About})

	return path, nil
}

func SaveGeneralToCSV(data scraper.GeneralData) (string, error) {
	if err := ensureOutputDir(); err != nil {
		return "", err
	}
	fileName := "general_data.csv"
	path := filepath.Join("output", fileName)
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{"Field", "Value"})
	writer.Write([]string{"URL", data.URL})
	writer.Write([]string{"Title", data.Title})
	writer.Write([]string{"Meta Description", data.MetaDescription})
	writer.Write([]string{"Content Preview", data.ContentPreview})
	writer.Write([]string{"Links", strings.Join(data.Links, "; ")})

	return path, nil
}
