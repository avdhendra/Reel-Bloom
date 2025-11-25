package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"reel-bloom/internal/store"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type RegisterUserPayload struct {
	Username string `json:"username" validate:"required,max=100"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload RegisterUserPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	user := &store.User{
		Username: payload.Username,
		Email:    payload.Email,
	}
	if err := user.Password.Set(payload.Password); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if err := app.store.Users.Create(r.Context(), user); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	if err := app.jsonResponse(w, http.StatusCreated, "user created", user); err != nil {
		app.internalServerError(w, r, err)
	}
}

type CreateUserTokenPayload struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Password string `json:"password" validate:"required,min=3,max=72"`
}

func randomID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (app *application) createTokenHandler(w http.ResponseWriter, r *http.Request) {
	var payload CreateUserTokenPayload
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	user, err := app.store.Users.GetByEmail(r.Context(), payload.Email)
	if err != nil {
		if err == store.ErrNotFound {
			app.unauthorizedErrorResponse(w, r, err)
			return
		}
		app.internalServerError(w, r, err)
		return
	}
	if err := user.Password.Compare(payload.Password); err != nil {
		app.unauthorizedErrorResponse(w, r, errors.New("invalid credentials"))
		return
	}

	now := time.Now()
	accessJTI := randomID()
	refreshJTI := randomID()

	accessClaims := jwt.MapClaims{
		"sub": user.ID,
		"iat": now.Unix(),
		"nbf": now.Unix(),
		"exp": now.Add(app.config.auth.token.exp).Unix(), // use tokenConfig.exp
		"iss": app.config.auth.token.iss,
		"aud": app.config.auth.token.iss,
		"jti": accessJTI,
		"typ": "access",
	}
	refreshClaims := jwt.MapClaims{
		"sub": user.ID,
		"iat": now.Unix(),
		"nbf": now.Unix(),
		"exp": now.Add(app.config.cookies.refreshTTL).Unix(),
		"iss": app.config.auth.token.iss,
		"aud": app.config.auth.token.iss,
		"jti": refreshJTI,
		"typ": "refresh",
	}

	accessToken, err := app.accessAuth.GenerateToken(accessClaims)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	refreshToken, err := app.refreshAuth.GenerateToken(refreshClaims)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	// Persist refresh JTI in Redis (if enabled)
	if app.cacheStorage.RefreshTokens != nil {
		if err := app.cacheStorage.RefreshTokens.Store(r.Context(), refreshJTI, user.ID, app.config.cookies.refreshTTL); err != nil {
			app.internalServerError(w, r, err)
			return
		}
	}

	app.setCookie(w, app.config.cookies.accessName, accessToken, app.config.cookies.accessTTL)
	app.setCookie(w, app.config.cookies.refreshName, refreshToken, app.config.cookies.refreshTTL)

	resp := map[string]any{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	}
	if err := app.jsonResponse(w, http.StatusCreated, "login successful", resp); err != nil {
		app.internalServerError(w, r, err)
	}
}

func (app *application) refreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(app.config.cookies.refreshName)
	if err != nil || c.Value == "" {
		app.unauthorizedErrorResponse(w, r, errors.New("missing refresh cookie"))
		return
	}

	jwtToken, err := app.refreshAuth.ValidateToken(c.Value)
	if err != nil {
		app.unauthorizedErrorResponse(w, r, err)
		return
	}
	claims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		app.unauthorizedErrorResponse(w, r, errors.New("invalid claims"))
		return
	}
	if typ, _ := claims["typ"].(string); typ != "refresh" {
		app.unauthorizedErrorResponse(w, r, errors.New("invalid token type"))
		return
	}
	jti, _ := claims["jti"].(string)

	// normalize subject into int64
	rawSub, ok := claims["sub"]
	if !ok {
		app.unauthorizedErrorResponse(w, r, errors.New("missing subject"))
		return
	}
	var subID int64
	switch v := rawSub.(type) {
	case float64:
		subID = int64(v)
	case string:
		subID, err = strconv.ParseInt(v, 10, 64)
		if err != nil {
			app.unauthorizedErrorResponse(w, r, errors.New("invalid subject"))
			return
		}
	default:
		app.unauthorizedErrorResponse(w, r, errors.New("invalid subject type"))
		return
	}

	// Check & rotate in Redis
	if app.cacheStorage.RefreshTokens != nil {
		ok, err := app.cacheStorage.RefreshTokens.IsActive(r.Context(), jti)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		if !ok {
			app.unauthorizedErrorResponse(w, r, errors.New("refresh revoked"))
			return
		}
		if err := app.cacheStorage.RefreshTokens.Revoke(r.Context(), jti); err != nil {
			app.internalServerError(w, r, err)
			return
		}
	}

	now := time.Now()
	newAccessJTI := randomID()
	newRefreshJTI := randomID()

	accessClaims := jwt.MapClaims{
		"sub": subID, "iat": now.Unix(), "nbf": now.Unix(),
		"exp": now.Add(app.config.auth.token.exp).Unix(),
		"iss": app.config.auth.token.iss, "aud": app.config.auth.token.iss,
		"jti": newAccessJTI, "typ": "access",
	}
	refreshClaims := jwt.MapClaims{
		"sub": subID, "iat": now.Unix(), "nbf": now.Unix(),
		"exp": now.Add(app.config.cookies.refreshTTL).Unix(),
		"iss": app.config.auth.token.iss, "aud": app.config.auth.token.iss,
		"jti": newRefreshJTI, "typ": "refresh",
	}

	accessToken, err := app.accessAuth.GenerateToken(accessClaims)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	refreshToken, err := app.refreshAuth.GenerateToken(refreshClaims)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}

	if app.cacheStorage.RefreshTokens != nil {
		if err := app.cacheStorage.RefreshTokens.Store(r.Context(), newRefreshJTI, subID, app.config.cookies.refreshTTL); err != nil {
			app.internalServerError(w, r, err)
			return
		}
	}

	app.setCookie(w, app.config.cookies.accessName, accessToken, app.config.cookies.accessTTL)
	app.setCookie(w, app.config.cookies.refreshName, refreshToken, app.config.cookies.refreshTTL)
	_ = app.jsonResponse(w, http.StatusOK, "tokens rotated", map[string]string{"status": "rotated"})
}

func (app *application) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(app.config.cookies.refreshName); err == nil && c.Value != "" {
		if jwtToken, err := app.refreshAuth.ValidateToken(c.Value); err == nil {
			if claims, ok := jwtToken.Claims.(jwt.MapClaims); ok {
				if jti, _ := claims["jti"].(string); jti != "" && app.cacheStorage.RefreshTokens != nil {
					_ = app.cacheStorage.RefreshTokens.Revoke(r.Context(), jti)
				}
			}
		}
	}
	app.clearCookie(w, app.config.cookies.accessName)
	app.clearCookie(w, app.config.cookies.refreshName)
	_ = app.jsonResponse(w, http.StatusOK, "logged out", map[string]string{"data": ""})
}
