package main

import (
	"context"
	"reel-bloom/internal/auth"
	"reel-bloom/internal/db"
	"reel-bloom/internal/env"
	"reel-bloom/internal/store"
	"reel-bloom/internal/store/cache"
	"reel-bloom/internal/utils"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"


	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3_Config "github.com/aws/aws-sdk-go-v2/config"

)



func main() {
	cfg := config{
		addr:        env.GetString("ADDR", ":8080"),
		apiURL:      env.GetString("EXTERNAL_URL", "localhost:8080"),
		frontendURL: env.GetString("FRONTEND_URL", "http://localhost:5173"),
		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@db:5432/REEL_BLOOM?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
		redisCfg: redisConfig{
			addr:    env.GetString("REDIS_ADDR", "localhost:6379"),
			pw:      env.GetString("REDIS_PW", ""),
			db:      env.GetInt("REDIS_DB", 0),
			enabled: env.GetBool("REDIS_ENABLED", false),
		},
		env: env.GetString("ENV", "development"),

		auth: authConfig{
			basic: basicConfig{
				user: env.GetString("AUTH_BASIC_USER", "admin"),
				pass: env.GetString("AUTH_BASIC_PASS", "admin"),
			},
			token: tokenConfig{
				accessSecret:  env.GetString("AUTH_ACCESS_SECRET", "access-secret-change-me"),
				refreshSecret: env.GetString("AUTH_REFRESH_SECRET", "refresh-secret-change-me"),
				iss:           env.GetString("AUTH_ISSUER", "reel-bloom"),
				exp: env.GetDuration("AUTH_ACCESS_EXP", 15*time.Minute),
				
			},
		},
		cookies: cookieConfig{
			domain:      env.GetString("COOKIE_DOMAIN", "localhost"),
			secure:      env.GetBool("COOKIE_SECURE", true), // true in prod; false only for local http
			sameSite:    utils.ParseSameSite(env.GetString("COOKIE_SAMESITE", "Lax")),
			accessName:  env.GetString("COOKIE_ACCESS_NAME", "rb_access"),
			refreshName: env.GetString("COOKIE_REFRESH_NAME", "rb_refresh"),
			accessTTL:   env.GetDuration("ACCESS_TTL", 15*time.Minute),
			refreshTTL:  env.GetDuration("REFRESH_TTL", 30*24*time.Hour),
		},

		s3: s3Config{
			region:        env.GetString("S3_REGION", "ap-south-1"),
			bucket:        env.GetString("S3_BUCKET", "your-bucket-name"),
			basePath:      env.GetString("S3_BASE_PATH", "reels/"),
			presignPUTTTL: env.GetDuration("S3_PRESIGN_PUT_TTL", 15*time.Minute),
			presignGETTTL: env.GetDuration("S3_PRESIGN_GET_TTL", 30*time.Minute),
		},
	}

	// Logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	// Main Database
	db, err := db.New(
		cfg.db.addr,
		cfg.db.maxOpenConns,
		cfg.db.maxIdleConns,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		logger.Fatal(err)
	}

	defer db.Close()
	logger.Info("database connection pool established")

	// Cache
	var rdb *redis.Client
	if cfg.redisCfg.enabled {
		rdb = cache.NewRedisClient(cfg.redisCfg.addr, cfg.redisCfg.pw, cfg.redisCfg.db)
		logger.Info("redis cache connection established")

		defer rdb.Close()
	}

	awsCfg, err := s3_Config.LoadDefaultConfig(context.Background(), s3_Config.WithRegion(cfg.s3.region))
	if err != nil {
		logger.Fatalw("aws config error", "err", err)
	}
	s3Client := s3.NewFromConfig(awsCfg)
	presigner := s3.NewPresignClient(s3Client)

	accessJWT := auth.NewJWTAuthenticator(cfg.auth.token.accessSecret, cfg.auth.token.iss, cfg.auth.token.iss)
	refreshJWT := auth.NewJWTAuthenticator(cfg.auth.token.refreshSecret, cfg.auth.token.iss, cfg.auth.token.iss)

	store := store.NewStorage(db)
	cacheStorage := cache.NewRedisStorage(rdb)

	app := &application{
		config:       cfg,
		store:        store,
		cacheStorage: cacheStorage,
		logger:       logger,
		accessAuth:  accessJWT,
		refreshAuth: refreshJWT,
		s3:           s3Client,
		s3Presign:    presigner,
	}

	mux := app.mount()

	logger.Fatal(app.run(mux))
}
