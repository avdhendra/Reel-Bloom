package main

import (
	"net/http"
	"time"
)

// in api.go
func (app *application) setCookie(w http.ResponseWriter, name, value string, maxAge time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Domain:   app.config.cookies.domain,
		MaxAge:   int(maxAge.Seconds()),
		Secure:   app.config.cookies.secure,
		HttpOnly: true,
		SameSite: app.config.cookies.sameSite,
	})
}

func (app *application) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Domain:   app.config.cookies.domain,
		MaxAge:   -1,
		Secure:   app.config.cookies.secure,
		HttpOnly: true,
		SameSite: app.config.cookies.sameSite,
	})
}
