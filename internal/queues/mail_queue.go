package services

import (
	"fmt"
	"log"

	"github.com/calebakeju/myapp/internal/models"
)

// MailQueue handles queuing emails
type MailQueue struct {
	// You can add fields for your mail provider (SendGrid, AWS SES, etc.)
}

// NewMailQueue creates a new mail queue
func NewMailQueue() *MailQueue {
	return &MailQueue{}
}

// QueueWelcomeEmail queues a welcome email for a newly created user
func (mq *MailQueue) QueueWelcomeEmail(user *models.User) error {
	// Log for now, but you can integrate with actual mail provider
	log.Printf("Queuing welcome email for user: %s (%s)\n", user.Username, user.Email)

	// Example: Send to a background job queue (Redis, RabbitMQ, etc.)
	// In production, you'd push this to a message queue
	mailJob := map[string]interface{}{
		"type":     "welcome_email",
		"email":    user.Email,
		"username": user.Username,
	}

	// TODO: Push mailJob to your queue (Redis, RabbitMQ, Bull, etc.)
	fmt.Printf("Mail job queued: %v\n", mailJob)

	return nil
}

// Example using a simple in-memory queue (for development)
type SimpleMailQueue struct {
	jobs chan map[string]interface{}
}

func NewSimpleMailQueue(bufferSize int) *SimpleMailQueue {
	smq := &SimpleMailQueue{
		jobs: make(chan map[string]interface{}, bufferSize),
	}
	// Start worker
	go smq.processJobs()
	return smq
}

func (smq *SimpleMailQueue) QueueWelcomeEmail(user *models.User) error {
	job := map[string]interface{}{
		"type":     "welcome_email",
		"email":    user.Email,
		"username": user.Username,
	}
	smq.jobs <- job
	return nil
}

func (smq *SimpleMailQueue) processJobs() {
	for job := range smq.jobs {
		log.Printf("Processing mail job: %v\n", job)
		// Actually send email here
		// sendEmail(job["email"], job["username"])
	}
}
