package newsletter

import (
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

const smtpTimeout = 20 * time.Second

type smtpSender struct {
	host     string
	port     int
	username string
	password string
	options  settings
}

func (s *smtpSender) Name() string {
	return "smtp"
}

// Send writes one multipart message over SMTP: STARTTLS when the server offers
// it, AUTH when credentials are set.
func (s *smtpSender) Send(message Message) (string, error) {
	address := net.JoinHostPort(s.host, strconv.Itoa(s.port))
	connection, err := net.DialTimeout("tcp", address, smtpTimeout)
	if err != nil {
		return "", fmt.Errorf("smtp: %w", err)
	}
	if err := connection.SetDeadline(time.Now().Add(smtpTimeout)); err != nil {
		connection.Close()
		return "", err
	}

	client, err := smtp.NewClient(connection, s.host)
	if err != nil {
		connection.Close()
		return "", fmt.Errorf("smtp: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return "", fmt.Errorf("smtp: starttls: %w", err)
		}
	}
	if s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return "", fmt.Errorf("smtp: auth: %w", err)
		}
	}
	if err := client.Mail(s.options.fromEmail); err != nil {
		return "", fmt.Errorf("smtp: nadawca: %w", err)
	}
	if err := client.Rcpt(message.To); err != nil {
		return "", fmt.Errorf("smtp: odbiorca: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return "", fmt.Errorf("smtp: treść: %w", err)
	}
	if _, err := writer.Write(s.messageBytes(message)); err != nil {
		writer.Close()
		return "", fmt.Errorf("smtp: treść: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("smtp: treść: %w", err)
	}
	if err := client.Quit(); err != nil && !errors.Is(err, net.ErrClosed) {
		return "", fmt.Errorf("smtp: zakończenie: %w", err)
	}
	return "", nil
}

func (s *smtpSender) messageBytes(message Message) []byte {
	boundary := "pk-newsletter-boundary"
	var builder strings.Builder
	builder.WriteString("From: " + mime.QEncoding.Encode("utf-8", s.options.fromName) + " <" + s.options.fromEmail + ">\r\n")
	builder.WriteString("To: " + message.To + "\r\n")
	builder.WriteString("Subject: " + mime.QEncoding.Encode("utf-8", message.Subject) + "\r\n")
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: multipart/alternative; boundary=\"" + boundary + "\"\r\n\r\n")
	builder.WriteString("--" + boundary + "\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n")
	builder.WriteString(message.Text + "\r\n")
	builder.WriteString("--" + boundary + "\r\nContent-Type: text/html; charset=utf-8\r\n\r\n")
	builder.WriteString(message.HTML + "\r\n")
	builder.WriteString("--" + boundary + "--\r\n")
	return []byte(builder.String())
}
