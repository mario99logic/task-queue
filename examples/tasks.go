package examples

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type EmailTask struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// TODO: replace these tasks with actual tasks.
func HandleEmail(ctx context.Context, payload json.RawMessage) (string, error) {
	var email EmailTask
	if err := json.Unmarshal(payload, &email); err != nil {
		return "", fmt.Errorf("failed to parse email payload: %w", err)
	}

	// Simulate sending email.
	fmt.Printf("📧 Sending email to %s: %s\n", email.To, email.Subject)
	time.Sleep(2 * time.Second) // Simulate work.

	return fmt.Sprintf("Email sent to %s", email.To), nil
}

// ImageTask represents an image processing task.
type ImageTask struct {
	ImageURL string `json:"image_url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

func HandleImageResize(ctx context.Context, payload json.RawMessage) (string, error) {
	var img ImageTask
	if err := json.Unmarshal(payload, &img); err != nil {
		return "", fmt.Errorf("invalid image payload: %w", err)
	}

	// Simulate image processing.
	fmt.Printf("🖼️  Resizing image %s to %dx%d\n", img.ImageURL, img.Width, img.Height)
	time.Sleep(3 * time.Second) // Simulate work.

	return fmt.Sprintf("Image resized: %s (%dx%d)", img.ImageURL, img.Width, img.Height), nil
}

// ReportTask represents a report generation task.
type ReportTask struct {
	ReportType string `json:"report_type"`
	UserID     string `json:"user_id"`
}

func HandleReportGeneration(ctx context.Context, payload json.RawMessage) (string, error) {
	var report ReportTask
	if err := json.Unmarshal(payload, &report); err != nil {
		return "", fmt.Errorf("invalid report payload: %w", err)
	}

	// Simulate report generation.
	fmt.Printf("📊 Generating %s report for user %s\n", report.ReportType, report.UserID)
	time.Sleep(4 * time.Second) // Simulate work.

	return fmt.Sprintf("Report generated: %s", report.ReportType), nil
}
