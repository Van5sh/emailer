# emailer

`emailer` is a small terminal-only Go CLI for sending emails over SMTP.

## Features

- Send one email to one recipient
- Send the same email multiple times
- Send one email to multiple recipients
- Send many different emails from a CSV file
- Validate recipient email addresses before sending
- Read SMTP settings from environment variables

## Requirements

- Go installed locally
- An SMTP account, such as Gmail with an App Password
- Environment variables configured in `.env` or your shell

## Install

```bash
go mod tidy
```

## Configuration

Create a `.env` file from `.env.example`:

```bash
cp .env.example .env
```

Example values:

```bash
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SENDER_EMAIL=your-email@gmail.com
```

## Gmail setup

If you use Gmail, generate a Google App Password and use that in `SMTP_PASSWORD`.
Do not use your normal Google account password.

## Send one email

```bash
go run . send \
  -t "person@example.com" \
  -s "Hello" \
  -b "Hello from Go"
```

## Send N copies

```bash
go run . send \
  -t "person@example.com" \
  -s "Hello" \
  -b "Hello from Go" \
  -c 5
```

## Send to multiple recipients

```bash
go run . send \
  -t "alice@example.com,bob@example.com" \
  -s "Hello" \
  -b "Hello everyone"
```

The CLI sends separate messages per recipient.

## Bulk CSV mode

```bash
go run . bulk --file examples/emails.csv
```

CSV format:

```csv
email,subject,body
alice@example.com,Welcome,Hello Alice
alice@example.com,Reminder,Complete your profile
bob@example.com,Welcome,Hello Bob
charlie@example.com,Update,Your account was updated
```

## Security notes

- Never commit `.env`
- Never hardcode SMTP credentials
- Do not print passwords or app passwords in logs or errors
- Keep rate limits and anti-spam protections in mind
- Use this CLI responsibly and stay within your provider's sending limits
