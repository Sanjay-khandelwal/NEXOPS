package emailtemplate

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/application"
)

//go:embed identity-organization/*.html
var templateFiles embed.FS

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) RenderVerification(data application.VerificationTemplateData) (string, error) {
	return r.render("identity-organization/email_verification.html", data)
}

func (r *Renderer) RenderWelcome(data application.WelcomeTemplateData) (string, error) {
	return r.render("identity-organization/welcome.html", data)
}

func (r *Renderer) render(name string, data any) (string, error) {
	content, err := fs.ReadFile(templateFiles, name)
	if err != nil {
		return "", fmt.Errorf("read email template %q: %w", name, err)
	}
	parsed, err := htmltemplate.New(name).Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("parse email template %q: %w", name, err)
	}

	var body bytes.Buffer
	if err := parsed.Execute(&body, data); err != nil {
		return "", fmt.Errorf("execute email template %q: %w", name, err)
	}
	return body.String(), nil
}

var _ application.EmailTemplateRenderer = (*Renderer)(nil)
