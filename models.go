package main

import "time"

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
