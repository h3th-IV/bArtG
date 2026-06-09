package services

import (
	"context"
	"fmt"

	"github.com/mrz1836/postmark"
	"github.com/rs/zerolog/log"
)

// EmailService wraps Postmark for transactional healthcare notifications.
// We use Postmark because of its excellent deliverability and template system.
type EmailService struct {
	client *postmark.Client
	from   string
}

func NewEmailService(apiKey, fromEmail string) *EmailService {
	if apiKey == "" {
		log.Warn().Msg("Postmark API key not configured; emails will be skipped")
		return &EmailService{from: fromEmail}
	}
	return &EmailService{
		client: postmark.NewClient(apiKey, ""),
		from:   fromEmail,
	}
}

func (s *EmailService) send(to, subject, htmlBody, textBody string) error {
	if s.client == nil {
		log.Info().Str("to", to).Str("subject", subject).Msg("email skipped (no Postmark key)")
		return nil
	}
	_, err := s.client.SendEmail(context.Background(), postmark.Email{
		From:     s.from,
		To:       to,
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	})
	return err
}

// SendFamilyInvite emails a family member their portal registration link.
func (s *EmailService) SendFamilyInvite(to, residentName, inviteURL string) error {
	subject := "You're invited to Shades Place Family Portal"
	html := "<p>You have been invited to access care updates for <strong>" + residentName + "</strong>.</p>" +
		"<p><a href=\"" + inviteURL + "\">Complete your registration</a></p>"
	text := "You have been invited to access care updates for " + residentName + ". Register at: " + inviteURL
	return s.send(to, subject, html, text)
}

// SendMedicationMissAlert notifies facility admin when a medication is logged as missed.
func (s *EmailService) SendMedicationMissAlert(to, residentName, medication string) error {
	subject := "Medication Missed Alert – " + residentName
	html := "<p>A medication was marked as <strong>missed</strong> for " + residentName + ".</p>" +
		"<p>Medication: " + medication + "</p>"
	text := "Medication missed for " + residentName + ": " + medication
	return s.send(to, subject, html, text)
}

// SendEmergencyIncidentAlert notifies admins of a high-severity incident.
func (s *EmailService) SendEmergencyIncidentAlert(to, residentName, incidentType, description string) error {
	subject := "EMERGENCY INCIDENT – " + residentName
	html := "<p><strong>Emergency incident reported</strong> for " + residentName + ".</p>" +
		"<p>Type: " + incidentType + "</p><p>" + description + "</p>"
	text := "Emergency incident for " + residentName + " - " + incidentType + ": " + description
	return s.send(to, subject, html, text)
}

// SendMonthlyBilling sends a billing statement notification to family members.
func (s *EmailService) SendMonthlyBilling(to, residentName, period string, amount float64) error {
	subject := "Monthly Billing Statement – " + residentName
	html := "<p>Your billing statement for <strong>" + period + "</strong> is ready.</p>" +
		"<p>Amount due: $" + formatAmount(amount) + "</p>"
	text := "Billing statement for " + residentName + " (" + period + "): $" + formatAmount(amount)
	return s.send(to, subject, html, text)
}

// SendShiftReminder reminds staff of an upcoming shift.
func (s *EmailService) SendShiftReminder(to, shiftTime string) error {
	subject := "Upcoming Shift Reminder"
	html := "<p>Reminder: You have a shift scheduled for <strong>" + shiftTime + "</strong>.</p>"
	text := "Reminder: You have a shift scheduled for " + shiftTime
	return s.send(to, subject, html, text)
}

func formatAmount(amount float64) string {
	return fmt.Sprintf("%.2f", amount)
}
