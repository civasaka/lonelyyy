package sender

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendVerificationEmail(email, token string) error {
	from := os.Getenv("EMAIL_LOGIN")
	password := os.Getenv("EMAIL_PASSWORD")
	to := email
	subject := "Email Confirmation"
	body := fmt.Sprintf("Confirm your email: http://localhost:8080/confirm?token=%s", token)

	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n")

	auth := smtp.PlainAuth("", from, password, "smtp.mail.ru")

	return smtp.SendMail("smtp.mail.ru:587", auth, from, []string{to}, msg)
}
