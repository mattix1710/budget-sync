package main

import (
	"fmt"
	"net/http"

	"github.com/mattix1710/budget-sync/internal/version"
)

func (app *application) defaultHTMLData(r *http.Request) map[string]any {
	data := map[string]any{
		"BaseURL": app.config.baseURL,
		"Version": version.Get(),
	}

	return data
}

func (app *application) backgroundTask(r *http.Request, fn func() error) {
	app.wg.Go(func() {
		defer func() {
			pv := recover()
			if pv != nil {
				app.reportServerError(r, fmt.Errorf("%v", pv))
			}
		}()

		err := fn()
		if err != nil {
			app.reportServerError(r, err)
		}
	})
}
