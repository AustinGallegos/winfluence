package email_test

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/email"
)

type smtpServerAuthConfig struct {
	Username string
	Password string
	Reject   bool
}

type smtpServerConfig struct {
	Response string
	Auth     *smtpServerAuthConfig
}

func startSMTPServerWithResponse(t *testing.T, resp string) (addr string, msg *string, done chan struct{}) {
	return startSMTPServerWithConfig(t, smtpServerConfig{Response: resp})
}

func startSMTPServerWithConfig(t *testing.T, cfg smtpServerConfig) (addr string, msg *string, done chan struct{}) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen error: %v", err)
	}
	done = make(chan struct{})
	var received string
	resp := cfg.Response
	if resp == "" {
		resp = "250 OK"
	}
	go func() {
		defer ln.Close()
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			t.Logf("accept error: %v", err)
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		w := bufio.NewWriter(conn)
		fmt.Fprint(w, "220 localhost\r\n")
		w.Flush()

		greeting, err := r.ReadString('\n')
		if err != nil {
			t.Logf("read greeting: %v", err)
			return
		}
		upperGreeting := strings.ToUpper(greeting)
		if strings.HasPrefix(upperGreeting, "EHLO") {
			if cfg.Auth != nil {
				fmt.Fprint(w, "250-localhost\r\n")
				fmt.Fprint(w, "250-AUTH PLAIN\r\n")
				fmt.Fprint(w, "250 OK\r\n")
			} else {
				fmt.Fprint(w, "250 OK\r\n")
			}
		} else {
			fmt.Fprint(w, "250 OK\r\n")
		}
		w.Flush()
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				t.Logf("read error: %v", err)
				return
			}
			switch {
			case strings.HasPrefix(line, "AUTH PLAIN"):
				if cfg.Auth == nil {
					fmt.Fprint(w, "503 AUTH command not supported\r\n")
					w.Flush()
					continue
				}
				payload := strings.TrimSpace(strings.TrimPrefix(line, "AUTH PLAIN"))
				if payload == "" {
					next, err := r.ReadString('\n')
					if err != nil {
						t.Logf("auth payload read error: %v", err)
						return
					}
					payload = strings.TrimSpace(next)
				}
				var username, password string
				if payload != "" {
					decoded, err := base64.StdEncoding.DecodeString(payload)
					if err != nil {
						fmt.Fprint(w, "501 Invalid base64 payload\r\n")
						w.Flush()
						continue
					}
					parts := strings.Split(string(decoded), "\x00")
					if len(parts) >= 3 {
						username = parts[len(parts)-2]
						password = parts[len(parts)-1]
					}
				}
				if cfg.Auth.Reject || (cfg.Auth.Username != "" && (cfg.Auth.Username != username || cfg.Auth.Password != password)) {
					fmt.Fprint(w, "535 Authentication failed\r\n")
				} else {
					fmt.Fprint(w, "235 Authentication successful\r\n")
				}
			case strings.HasPrefix(line, "MAIL FROM"):
				fmt.Fprint(w, "250 OK\r\n")
			case strings.HasPrefix(line, "RCPT TO"):
				fmt.Fprint(w, "250 OK\r\n")
			case strings.HasPrefix(line, "DATA"):
				fmt.Fprint(w, "354 End data with <CR><LF>.<CR><LF>\r\n")
				w.Flush()
				var lines []string
				for {
					dl, err := r.ReadString('\n')
					if err != nil {
						t.Logf("data read error: %v", err)
						return
					}
					if dl == ".\r\n" {
						break
					}
					lines = append(lines, dl)
				}
				received = strings.Join(lines, "")
				fmt.Fprintf(w, "%s\r\n", resp)
			case strings.HasPrefix(line, "QUIT"):
				fmt.Fprint(w, "221 Bye\r\n")
				w.Flush()
				return
			default:
				fmt.Fprint(w, "250 OK\r\n")
			}
			w.Flush()
		}
	}()
	return ln.Addr().String(), &received, done
}

func startSMTPServer(t *testing.T) (addr string, msg *string, done chan struct{}) {
	return startSMTPServerWithResponse(t, "250 OK")
}

func TestSMTPSenderSend(t *testing.T) {
	cases := []struct {
		name        string
		sender      email.SMTPSender
		to          string
		subject     string
		body        string
		useSrv      bool
		srvResp     string
		authConfig  *smtpServerAuthConfig
		wantErr     bool
		errContains string
	}{
		{
			name:    "success",
			sender:  email.SMTPSender{From: "from@example.com"},
			to:      "to@example.com",
			subject: "subject",
			body:    "body",
			useSrv:  true,
			srvResp: "250 OK",
			wantErr: false,
		},
		{
			name:    "connection error",
			sender:  email.SMTPSender{Addr: "127.0.0.1:1", From: "from@example.com"},
			to:      "to@example.com",
			subject: "subject",
			body:    "body",
			useSrv:  false,
			wantErr: true,
		},
		{
			name:        "server error",
			sender:      email.SMTPSender{From: "from@example.com"},
			to:          "to@example.com",
			subject:     "subject",
			body:        "body",
			useSrv:      true,
			srvResp:     "550 Requested action not taken",
			wantErr:     true,
			errContains: "550",
		},
		{
			name: "success with auth",
			sender: email.SMTPSender{
				From:     "from@example.com",
				Username: "user",
				Password: "pass",
			},
			to:         "to@example.com",
			subject:    "subject",
			body:       "body",
			useSrv:     true,
			srvResp:    "250 OK",
			authConfig: &smtpServerAuthConfig{Username: "user", Password: "pass"},
			wantErr:    false,
		},
		{
			name: "auth failure",
			sender: email.SMTPSender{
				From:     "from@example.com",
				Username: "user",
				Password: "wrong",
			},
			to:          "to@example.com",
			subject:     "subject",
			body:        "body",
			useSrv:      true,
			srvResp:     "250 OK",
			authConfig:  &smtpServerAuthConfig{Username: "user", Password: "pass"},
			wantErr:     true,
			errContains: "535",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var received *string
			var done chan struct{}
			if tc.useSrv {
				resp := tc.srvResp
				if resp == "" {
					resp = "250 OK"
				}
				cfg := smtpServerConfig{Response: resp, Auth: tc.authConfig}
				addr, msg, d := startSMTPServerWithConfig(t, cfg)
				tc.sender.Addr = addr
				received, done = msg, d
			}
			err := tc.sender.Send(tc.to, tc.subject, tc.body)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("error %q does not contain %q", err, tc.errContains)
				}
				if tc.useSrv {
					<-done
				}
				return
			}
			if err != nil {
				t.Fatalf("Send returned error: %v", err)
			}
			<-done
			expected := fmt.Sprintf(
				"From: WinFluence <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n",
				tc.sender.From,
				tc.to,
				tc.subject,
				tc.body,
			)
			if received == nil || *received != expected {
				t.Errorf("received %q, want %q", func() string {
					if received != nil {
						return *received
					}
					return ""
				}(), expected)
			}
		})
	}
}
