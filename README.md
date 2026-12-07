# RU Menu Counter

Go service that tracks WhatsApp newsletter subscribers for the [ru-menu](https://github.com/ghlps/ru-menu) project.

## Data Flow

```text
WhatsApp newsletters -> ru-menu-counter -> GitHub repository README and description
```

The service retrieves subscriber counts and updates the ru-menu repository with the current DAU statistics.

## Features

- Connects to WhatsApp through whatsmeow.
- Fetches subscriber counts from configured newsletters.
- Updates the GitHub repository description.
- Updates the detailed DAU section in the ru-menu README.
- Stores the WhatsApp session in SQLite and S3.

## Local Setup

Requirements: Go 1.25+, Docker, AWS credentials, and a GitHub personal access token.

Create `.env`:

```env
PAT_TOKEN=your-github-token
GITHUB_REPOSITORY=ghlps/ru-menu
S3_BUCKET_NAME=your-bucket
DB_FILE_NAME=session.db
NUMBER_NEWSLETTERS=4
NEWSLETTER_JID1=your-newsletter-jid
NEWSLETTER_NAME1=Newsletter
```

Run:

```bash
go run .
```

Run with Docker:

```bash
docker compose -f docker-compose-prd.yml up -d
```

The counter is normally run as an AWS Lambda or scheduled service.
