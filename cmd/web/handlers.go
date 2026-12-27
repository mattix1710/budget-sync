package main

import (
	"fmt"
	"net/http"
)

const MAX_UPLOAD_SIZE = 1024 * 1024 * 100 // 100MB

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		app.notFound(w, r)
		return
	}

	data := app.defaultHTMLData(r)

	err := app.html.RenderBase(w, http.StatusOK, data, "pages/home.tmpl")
	if err != nil {
		app.serverError(w, r, err)
	}
}

func (app *application) uploadSpreadsheet(w http.ResponseWriter, r *http.Request) {
	var form struct {
		FileName int `form:"spreadsheet-upload-file"`
	}

	switch r.Method {
	case http.MethodGet:
		data := app.defaultHTMLData(r)
		data["Form"] = form

		err := app.html.RenderBase(w, http.StatusOK, data, "pages/upload.tmpl")
		if err != nil {
			app.serverError(w, r, err)
		}
	case http.MethodPost:
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Get a reference to the fileHeaders
		files := r.MultipartForm.File["spreadsheet-upload-file"]

		for _, fileHeader := range files {
			file, err := fileHeader.Open()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			defer file.Close()

			buff := make([]byte, 512)
			_, err = file.Read(buff)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			filetype := http.DetectContentType(buff)
			app.logger.Debug(fmt.Sprintf("Filetype of a file uploaded: {%s}", filetype))
		}
	}
}
