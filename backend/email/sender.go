package email

import (
	"fmt"
	"net"
	"net/smtp"
)

type Sender interface {
	Send(to, subject, body string) error
}

type SMTPSender struct {
	Addr     string
	Username string
	Password string
	From     string
}

func (s *SMTPSender) Send(to, subject, body string) error {
	fromHeader := fmt.Sprintf("WinFluence <%s>", s.From)

	msg := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n",
		fromHeader,
		to,
		subject,
		body,
	)

	var auth smtp.Auth
	if s.Username != "" {
		host := "email-smtp.us-west-1.amazonaws.com"
		if s.Addr != "" {
			if h, _, err := net.SplitHostPort(s.Addr); err == nil && h != "" {
				host = h
			}
		}
		auth = smtp.PlainAuth("", s.Username, s.Password, host)
	}

	return smtp.SendMail(s.Addr, auth, s.From, []string{to}, []byte(msg))
}
