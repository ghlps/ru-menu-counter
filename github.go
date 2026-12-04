package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/go-github/v57/github"
	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

type ghCfg struct {
	GithubToken string
	Owner       string
	Repo        string
}

type ghUpdter struct {
	client *github.Client
	config ghCfg
}

func NewGitHubUpdater(config ghCfg) *ghUpdter {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: config.GithubToken},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &ghUpdter{
		client: client,
		config: config,
	}
}

func (g *ghUpdter) UpdateRepoDescription(ctx context.Context, subscriberCount int) error {
	description := fmt.Sprintf("With %d DAU, this repository stores 3 microservices created for a solution for university students (UFPR) to receive the daily college restaurant menu on multiple WhatsApp Groups. Using AWS, the project includes a scraper for menu data extraction and a WhatsApp sender for distribution", subscriberCount)

	repo := &github.Repository{
		Description: github.String(description),
	}

	_, _, err := g.client.Repositories.Edit(ctx, g.config.Owner, g.config.Repo, repo)
	if err != nil {
		return fmt.Errorf("failed to update repository description: %w", err)
	}

	log.Printf("Successfully updated repository description with %d subscribers", subscriberCount)
	return nil
}

func (g *ghUpdter) UpdateReadmeDAU(ctx context.Context, subscriberCount int) error {
	fileContent, _, _, err := g.client.Repositories.GetContents(
		ctx,
		g.config.Owner,
		g.config.Repo,
		"README.md",
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to get README: %w", err)
	}

	content, err := base64.StdEncoding.DecodeString(*fileContent.Content)
	if err != nil {
		return fmt.Errorf("failed to decode README content: %w", err)
	}

	re := regexp.MustCompile(`(\d{1,3}(?:,\d{3})*|\d+)\s+daily active users`)

	formattedCount := formatNumber(subscriberCount)
	updatedContent := re.ReplaceAllString(string(content), fmt.Sprintf("%s daily active users", formattedCount))

	opts := &github.RepositoryContentFileOptions{
		Message: github.String(fmt.Sprintf("ru-counter: Update DAU to %s users (from WhatsApp newsletter subscribers)", formattedCount)),
		Content: []byte(updatedContent),
		SHA:     fileContent.SHA,
		Branch:  github.String("main"),
	}

	_, _, err = g.client.Repositories.UpdateFile(
		ctx,
		g.config.Owner,
		g.config.Repo,
		"README.md",
		opts,
	)
	if err != nil {
		return fmt.Errorf("failed to update README: %w", err)
	}

	log.Printf("Successfully updated README with %d subscribers as DAU", subscriberCount)
	return nil
}

type NewsletterInfo struct {
	Name        string `json:"name"`
	JID         string `json:"jid"`
	Subscribers int    `json:"subscribers"`
	DailyViews  int    `json:"dailyViews"`
}

type NewsletterData struct {
	Total       int              `json:"total"`
	Newsletters []NewsletterInfo `json:"newsletters"`
	UpdatedAt   time.Time        `json:"updatedAt"`
}

func (g *ghUpdter) UpdateDetailedDAU(ctx context.Context, data *NewsletterData) error {
	fileContent, _, _, err := g.client.Repositories.GetContents(
		ctx,
		g.config.Owner,
		g.config.Repo,
		"README.md",
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to get README: %w", err)
	}

	content, err := base64.StdEncoding.DecodeString(*fileContent.Content)
	if err != nil {
		return fmt.Errorf("failed to decode README content: %w", err)
	}

	timestamp := data.UpdatedAt.UTC().Format("02/01/2006 15:04:05 MST")

	var newsletterLines []string
	for _, newsletter := range data.Newsletters {
		newsletterLines = append(newsletterLines, fmt.Sprintf("- %s = %d users, %d views today", newsletter.Name, newsletter.Subscribers, newsletter.DailyViews))
	}

	dauBlock := fmt.Sprintf(`Right now, the system has **%d daily active users** who receive the menu every day.

%s

Last updated at %s`, data.Total, strings.Join(newsletterLines, "\n"), timestamp)

	dauBlockPattern := `Right now, the system has[\s\S]*?Last updated at [^\n\r]*`
	dauBlockRe := regexp.MustCompile(dauBlockPattern)

	var updatedContent string
	if dauBlockRe.MatchString(string(content)) {
		updatedContent = dauBlockRe.ReplaceAllString(string(content), dauBlock)
	} else {
		updatedContent = string(content) + "\n\n" + dauBlock
	}

	opts := &github.RepositoryContentFileOptions{
		Message: github.String(fmt.Sprintf("ru-counter: Update DAU to %d users with detailed breakdown (updated at %s)", data.Total, data.UpdatedAt.UTC().Format("02/01/2006 15:04:05 MST"))),
		Content: []byte(updatedContent),
		SHA:     fileContent.SHA,
		Branch:  github.String("main"),
	}

	_, _, err = g.client.Repositories.UpdateFile(
		ctx,
		g.config.Owner,
		g.config.Repo,
		"README.md",
		opts,
	)
	if err != nil {
		return fmt.Errorf("failed to update README: %w", err)
	}

	log.Printf("Successfully updated README with detailed DAU: %d total users across %d newsletters", data.Total, len(data.Newsletters))
	return nil
}

func formatNumber(n int) string {
	return strconv.Itoa(n)
}

func (g *ghUpdter) GetCurrentDAU(ctx context.Context) (int, error) {
	fileContent, _, _, err := g.client.Repositories.GetContents(
		ctx,
		g.config.Owner,
		g.config.Repo,
		"README.md",
		nil,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to get README: %w", err)
	}

	content, err := base64.StdEncoding.DecodeString(*fileContent.Content)
	if err != nil {
		return 0, fmt.Errorf("failed to decode README content: %w", err)
	}

	re := regexp.MustCompile(`(\d{1,3}(?:,\d{3})*|\d+)\s+daily active users`)
	matches := re.FindStringSubmatch(string(content))

	if len(matches) < 2 {
		return 0, fmt.Errorf("could not find DAU in README")
	}

	dauStr := regexp.MustCompile(`,`).ReplaceAllString(matches[1], "")
	dau, err := strconv.Atoi(dauStr)
	if err != nil {
		return 0, fmt.Errorf("failed to parse DAU: %w", err)
	}

	return dau, nil
}

func (g *ghUpdter) PerformWeeklyUpdate() {
	ctx := context.Background()

	log.Println("Starting weekly update...")

	currentDAU, err := g.GetCurrentDAU(ctx)
	if err != nil {
		log.Printf("Error getting current DAU: %v", err)
		return
	}

	log.Printf("Current DAU: %d", currentDAU)

	newDAU := currentDAU

	if err := g.UpdateRepoDescription(ctx, newDAU); err != nil {
		log.Printf("Error updating description: %v", err)
		return
	}

	if err := g.UpdateReadmeDAU(ctx, newDAU); err != nil {
		log.Printf("Error updating README: %v", err)
		return
	}

	log.Printf("Weekly update completed successfully! Updated DAU from %d to %d", currentDAU, newDAU)
}

func LoadConfig() (ghCfg, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file, relying on environment variables")
	}

	githubPatToken := os.Getenv("PAT_TOKEN")
	if githubPatToken == "" {
		return ghCfg{}, fmt.Errorf("PAT_TOKEN environment variable not set")
	}

	return ghCfg{
		GithubToken: githubPatToken,
		Owner:       "ghlps",
		Repo:        "ru-menu",
	}, nil
}
