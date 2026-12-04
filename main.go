package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		lambda.Start(handler)
		return
	}

	dryRun := flag.Bool("dry-run", false, "fetch newsletter data and print it without updating GitHub")
	flag.Parse()

	if err := run(*dryRun); err != nil {
		log.Fatal(err)
	}
}

func handler() error {
	return run(false)
}

func run(dryRun bool) error {
	log.Printf("Starting WhatsApp Newsletter Counter and GitHub Updater...")

	updateTime := time.Now()
	utcTime := updateTime.UTC()
	log.Printf("Update started at: %s\n", utcTime.Format("02/01/2006 15:04:05 MST"))

	log.Printf("Fetching WhatsApp newsletter data...")
	newsletterData, err := GetDetailedNewsletterData()
	if err != nil {
		return fmt.Errorf("Error getting newsletter data: %v", err)
	}

	log.Printf("✅ WhatsApp data retrieved successfully!")
	log.Printf("Total subscribers: %d\n", newsletterData.Total)
	for _, newsletter := range newsletterData.Newsletters {
		log.Printf("- %s: %d subscribers\n", newsletter.Name, newsletter.Subscribers)
	}

	newsletterData.UpdatedAt = updateTime
	if dryRun {
		log.Printf("Dry run enabled; skipping GitHub updates.")
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(newsletterData); err != nil {
			return fmt.Errorf("failed to print newsletter data: %w", err)
		}
		return nil
	}

	log.Printf("Loading GitHub configuration...")
	config, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load GitHub config: %w", err)
	}

	updater := NewGitHubUpdater(config)

	log.Printf("Updating GitHub repository...")
	ctx := context.Background()

	if err := updater.UpdateRepoDescription(ctx, newsletterData.Total); err != nil {
		return fmt.Errorf("failed to update repository description: %w", err)
	}

	if err := updater.UpdateDetailedDAU(ctx, &NewsletterData{
		Total:       newsletterData.Total,
		Newsletters: convertNewsletterInfo(newsletterData.Newsletters),
		UpdatedAt:   updateTime,
	}); err != nil {
		return fmt.Errorf("failed to update README DAU: %w", err)
	}

	log.Printf("Successfully updated GitHub repository with %d subscribers across %d newsletters!\n",
		newsletterData.Total, len(newsletterData.Newsletters))
	log.Printf("Last updated at %s\n", utcTime.Format("02/01/2006 15:04:05 MST"))

	return nil
}

func convertNewsletterInfo(whatsappNewsletters []NewsletterInfo) []NewsletterInfo {
	var githubNewsletters []NewsletterInfo
	for _, wn := range whatsappNewsletters {
		githubNewsletters = append(githubNewsletters, NewsletterInfo{
			Name:        wn.Name,
			JID:         wn.JID,
			Subscribers: wn.Subscribers,
			DailyViews:  wn.DailyViews,
		})
	}
	return githubNewsletters
}
