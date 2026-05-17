package email_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/AustinGallegos/Parimutuel/backend/email"
)

func TestRenderForgotPassword(t *testing.T) {
	data := email.ForgotPasswordTemplateData{
		Logo:    "https://example.com/logo.png",
		Minutes: 42,
		Link:    "https://example.com/reset?token=abc123",
	}
	html, err := email.RenderForgotPassword(data)
	if err != nil {
		t.Fatalf("RenderForgotPassword returned error: %v", err)
	}

	checks := []struct {
		name string
		want string
	}{
		{
			name: "logo",
			want: fmt.Sprintf("src=\"%s\"", data.Logo),
		},
		{
			name: "minutes",
			want: fmt.Sprintf("within the next %d minutes", data.Minutes),
		},
		{
			name: "link",
			want: fmt.Sprintf("href=\"%s\"", data.Link),
		},
		{
			name: "link text",
			want: data.Link,
		},
	}

	for _, tc := range checks {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(html, tc.want) {
				t.Fatalf("rendered template missing %s: %q", tc.name, tc.want)
			}
		})
	}

	if strings.Contains(html, "{{") {
		t.Fatalf("rendered template contains unexpanded placeholder: %q", html)
	}
}

func TestRenderSignupVerification(t *testing.T) {
	data := email.SignupVerificationTemplateData{
		Logo: "https://example.com/logo.svg",
		Link: "https://example.com/verify?token=def456",
	}

	html, err := email.RenderSignupVerification(data)
	if err != nil {
		t.Fatalf("RenderSignupVerification returned error: %v", err)
	}

	checks := []struct {
		name string
		want string
	}{
		{
			name: "logo",
			want: fmt.Sprintf("src=\"%s\"", data.Logo),
		},
		{
			name: "link",
			want: fmt.Sprintf("href=\"%s\"", data.Link),
		},
		{
			name: "link text",
			want: data.Link,
		},
	}

	for _, tc := range checks {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(html, tc.want) {
				t.Fatalf("rendered template missing %s: %q", tc.name, tc.want)
			}
		})
	}

	if strings.Contains(html, "{{") {
		t.Fatalf("rendered template contains unexpanded placeholder: %q", html)
	}
}
