package response

import (
	"bytes"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/mattix1710/budget-sync/internal/funcs"
)

type HTMLRenderer struct {
	fs fs.FS
	ts *template.Template
}

func NewHTMLRenderer(fs fs.FS, defaultFiles ...string) (*HTMLRenderer, error) {
	ts := template.New("").Funcs(funcs.TemplateFuncs)

	if len(defaultFiles) > 0 {
		var err error

		ts, err = ts.ParseFS(fs, defaultFiles...)
		if err != nil {
			return nil, err
		}
	}

	return &HTMLRenderer{fs: fs, ts: ts}, nil
}

func (h *HTMLRenderer) RenderBase(w http.ResponseWriter, status int, data any, additionalFiles ...string) error {
	return h.Render(w, status, data, "base", additionalFiles...)
}

func (h *HTMLRenderer) RenderBaseWithHeaders(w http.ResponseWriter, status int, data any, headers http.Header, additionalFiles ...string) error {
	return h.RenderWithHeaders(w, status, data, headers, "base", additionalFiles...)
}

func (h *HTMLRenderer) Render(w http.ResponseWriter, status int, data any, templateName string, additionalFiles ...string) error {
	return h.RenderWithHeaders(w, status, data, nil, templateName, additionalFiles...)
}

func (h *HTMLRenderer) RenderWithHeaders(w http.ResponseWriter, status int, data any, headers http.Header, templateName string, additionalFiles ...string) error {
	ts, err := h.ts.Clone()
	if err != nil {
		return err
	}

	if len(additionalFiles) > 0 {
		ts, err = ts.ParseFS(h.fs, additionalFiles...)
		if err != nil {
			return err
		}
	}

	buf := new(bytes.Buffer)

	err = ts.ExecuteTemplate(buf, templateName, data)
	if err != nil {
		return err
	}

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(status)
	buf.WriteTo(w)

	return nil
}
