package main

import (
	"bytes"
	"embed"
	"fmt"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var messageTemplateFS embed.FS

type templateWrapper struct {
	templates *template.Template
}

func newTemplateWrapper() (*templateWrapper, error) {
	tmpl, err := template.New("messages").ParseFS(messageTemplateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	return &templateWrapper{templates: tmpl}, nil
}

func normalizeTemplateName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "templates/")
	return name
}

func (w *templateWrapper) Render(templateName string, data any) (string, error) {
	templateName = normalizeTemplateName(templateName)
	if templateName == "" {
		return "", fmt.Errorf("template name is required")
	}

	target := w.templates.Lookup(templateName)
	if target == nil {
		target = w.templates.Lookup("templates/" + templateName)
	}
	if target == nil {
		return "", fmt.Errorf("template %q not found", templateName)
	}

	var out bytes.Buffer
	if err := w.templates.ExecuteTemplate(&out, target.Name(), data); err != nil {
		return "", fmt.Errorf("execute template %q: %w", templateName, err)
	}

	return strings.TrimSpace(out.String()), nil
}

// renderMessageTemplate renders one embedded message template using the provided data payload.
func (app *application) renderMessageTemplate(templateName string, data any) (string, error) {
	if app.templates == nil {
		return "", fmt.Errorf("template wrapper is not initialized")
	}

	return app.templates.Render(templateName, data)
}
