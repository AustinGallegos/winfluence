package email

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed templates/*.html
var templateFS embed.FS

var emailTemplates = template.Must(template.New("emails").ParseFS(templateFS, "templates/*.html"))

func renderTemplate(name string, data any) (string, error) {
	var buf bytes.Buffer
	if err := emailTemplates.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

type ForgotPasswordTemplateData struct {
	Logo    string
	Minutes int
	Link    string
}

type SignupVerificationTemplateData struct {
	Logo string
	Link string
}

func RenderForgotPassword(data ForgotPasswordTemplateData) (string, error) {
	return renderTemplate("forgot_password.html", data)
}

func RenderSignupVerification(data SignupVerificationTemplateData) (string, error) {
	return renderTemplate("signup_verification.html", data)
}
