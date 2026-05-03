package server

import (
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

type EmailSender struct {
	host     string
	port     string
	username string
	password string
	from     string
	to       string
}

type FormSubmission struct {
	Name     string `json:"name"`
	Service  string `json:"service"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Location string `json:"location"`
	Message  string `json:"message"`
}

func NewEmailSender() *EmailSender {
	return &EmailSender{
		host:     getEnv("SMTP_HOST", "mail.smtp2go.com"),
		port:     getEnv("SMTP_PORT", "587"),
		username: os.Getenv("SMTP_USERNAME"),
		password: os.Getenv("SMTP_PASSWORD"),
		from:     getEnv("SMTP_FROM", "noreply@bonmech.ca"),
		to:       getEnv("SMTP_TO", "info@bonmech.ca"),
	}
}

func (e *EmailSender) SendFormSubmission(form FormSubmission) error {
	// Build email body
	subject := fmt.Sprintf("New Appointment Request from %s", form.Name)
	body := e.formatEmailBody(form)

	// Construct email message
	message := fmt.Sprintf("From: %s\r\n"+
		"To: %s\r\n"+
		"Subject: %s\r\n"+
		"MIME-Version: 1.0\r\n"+
		"Content-Type: text/plain; charset=UTF-8\r\n"+
		"\r\n"+
		"%s", e.from, e.to, subject, body)

	// Setup authentication
	auth := smtp.PlainAuth("", e.username, e.password, e.host)

	// Send email
	addr := fmt.Sprintf("%s:%s", e.host, e.port)
	err := smtp.SendMail(addr, auth, e.from, []string{e.to}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

func (e *EmailSender) formatEmailBody(form FormSubmission) string {
	var builder strings.Builder

	builder.WriteString("New appointment request received from BonMech website\n\n")
	builder.WriteString("=== Contact Information ===\n")
	builder.WriteString(fmt.Sprintf("Name: %s\n", form.Name))
	builder.WriteString(fmt.Sprintf("Email: %s\n", form.Email))
	builder.WriteString(fmt.Sprintf("Phone: %s\n", form.Phone))
	builder.WriteString(fmt.Sprintf("Location: %s\n\n", form.Location))
	builder.WriteString("=== Service Request ===\n")
	builder.WriteString(fmt.Sprintf("Service: %s\n\n", form.Service))
	builder.WriteString("=== Message ===\n")
	builder.WriteString(form.Message)
	builder.WriteString("\n\n---\n")
	builder.WriteString("This email was sent from the BonMech contact form.\n")

	return builder.String()
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
