package handlers

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

//go:embed templates/*
var templateFS embed.FS

type WebHandler struct {
	tmpl *template.Template
}

func NewWebHandler() (*WebHandler, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		return nil, err
	}
	return &WebHandler{tmpl: tmpl}, nil
}

func (h *WebHandler) Page(c *ginext.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")

	if err := h.tmpl.Execute(c.Writer, nil); err != nil {
		http.Error(c.Writer, "template error", http.StatusInternalServerError)
	}
}
