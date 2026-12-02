package main

import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

var loadEnvOnce sync.Once

func loadEnv() {
	loadEnvOnce.Do(func() {
		if err := godotenv.Load(); err != nil {
			log.Printf("Warning: Could not load .env file, relying on environment variables")
		}
	})
}

type ghCfg struct {
	GithubToken string
	Owner       string
	Repo        string
}

func LoadConfig() (ghCfg, error) {
	loadEnv()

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
