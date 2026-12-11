package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"inspirate-consulting/internal/data/resend/emailclient"
	"inspirate-consulting/internal/models"
)

var (
	emailClient *emailclient.EmailClient
	senderEmail string
	appURL      string
)

func Handler(ctx context.Context, event events.SQSEvent) error {
	for _, record := range event.Records {
		var notification models.AccountEmailNotificationRequestBody
		if err := json.Unmarshal([]byte(record.Body), &notification); err != nil {
			log.Printf("failed to parse message %s: %v", record.MessageId, err)
			return err
		}

		loginURL := fmt.Sprintf("%s/login", appURL)

		subject, body := formatEmail(notification, loginURL)

		result, err := emailClient.Send(ctx, emailclient.Email{
			From:           senderEmail,
			To:             []string{notification.UserEmail},
			Subject:        subject,
			HTML:           body,
			IdempotencyKey: record.MessageId,
		})
		if err != nil {
			log.Printf("failed to send message %s: %v", record.MessageId, err)
			return err
		}

		log.Printf("sent %s email to %s (resend id %s)", notification.EmailType, notification.UserEmail, result.ID)
	}
	return nil
}

func formatEmail(n models.AccountEmailNotificationRequestBody, loginURL string) (string, string) {
	if n.EmailType == models.PasswordReset {
		return passwordResetEmail(n.Name, n.TempPassword, loginURL)
	}
	return accountCreatedEmail(n.Name, n.TempPassword, loginURL)
}

func main() {
	var err error
	emailClient, err = emailclient.NewEmailClient(os.Getenv("RESEND_API_KEY"))
	if err != nil {
		log.Fatalf("RESEND_API_KEY env variable must be set: %v", err)
	}

	senderEmail = os.Getenv("SENDER_EMAIL")
	if senderEmail == "" {
		log.Fatal("SENDER_EMAIL env variable not set")
	}

	appURL = os.Getenv("APP_URL")
	if appURL == "" {
		log.Fatal("APP_URL env variable not set")
	}

	lambda.Start(Handler)
}
