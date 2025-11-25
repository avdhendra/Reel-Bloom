package main

import (
	"context"
	"errors"
	"expvar"
	"net/http"
	"os"
	"os/signal"
	"reel-bloom/internal/auth"
	"reel-bloom/internal/env"
	"reel-bloom/internal/store"
	"reel-bloom/internal/store/cache"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"go.uber.org/zap"
)

type s3Config struct {
	region        string
	bucket        string
	basePath      string 
	presignPUTTTL time.Duration
	presignGETTTL time.Duration
}
type application struct {
	config       config
	store        store.Storage
	cacheStorage cache.Storage
	logger       *zap.SugaredLogger
	accessAuth   auth.Authenticator
	refreshAuth  auth.Authenticator
	s3           *s3.Client
	s3Presign    *s3.PresignClient
}

type config struct {
	addr        string
	db          dbConfig
	env         string
	apiURL      string
	frontendURL string
	auth        authConfig
	redisCfg    redisConfig
	cookies     cookieConfig
	s3          s3Config
}

type redisConfig struct {
	addr    string
	pw      string
	db      int
	enabled bool
}

type authConfig struct {
	basic basicConfig
	token tokenConfig
}

type tokenConfig struct {
	accessSecret  string
	refreshSecret string
	exp           time.Duration 
	iss           string
}

type basicConfig struct {
	user string
	pass string
}

type cookieConfig struct {
	domain      string
	secure      bool
	sameSite    http.SameSite 
	accessName  string
	refreshName string
	accessTTL   time.Duration
	refreshTTL  time.Duration
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{env.GetString("CORS_ALLOWED_ORIGIN", "http://localhost:3000")},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))


	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/v1", func(r chi.Router) {

		r.With(app.BasicAuthMiddleware()).Get("/debug/vars", expvar.Handler().ServeHTTP)

		r.Route("/reel", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			

			//user
			r.Get("/user", app.userHandler)


			// Upload flow
			r.Post("/upload-url", app.getPresignedUploadURL) // get PUT URL
			r.Post("/", app.createReelHandler)               

			// Feed & CRUD
			r.Get("/feed", app.getFeedHandler) // infinite scroll feed
			r.Get("/my-feed", app.getMyReelsHandler)
			r.Get("/{reelID}", app.getReelHandler)
			r.Post("/{reelID}/seen", app.markSeenHandler) // mark watched
			
		})

		// Public routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", app.registerUserHandler)
			r.Post("/login", app.createTokenHandler)
			r.Post("/refresh", app.refreshTokenHandler)
			r.Post("/logout", app.logoutHandler)
		})
	})

	return r
}

func (app *application) run(mux http.Handler) error {

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      mux,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	shutdown := make(chan error)

	go func() {
		quit := make(chan os.Signal, 1)

		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		app.logger.Infow("signal caught", "signal", s.String())

		shutdown <- srv.Shutdown(ctx)
	}()

	app.logger.Infow("server has started", "addr", app.config.addr, "env", app.config.env)

	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdown
	if err != nil {
		return err
	}

	app.logger.Infow("server has stopped", "addr", app.config.addr, "env", app.config.env)

	return nil
}
