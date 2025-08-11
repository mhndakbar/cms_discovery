package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/mhndakbar/cms-discovery/internal/api"
	"github.com/mhndakbar/cms-discovery/internal/app"
	db "github.com/mhndakbar/cms-discovery/internal/db"
	pgrepo "github.com/mhndakbar/cms-discovery/internal/repository/postgres"
	"github.com/mhndakbar/cms-discovery/internal/services"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Error loading .env file %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Printf("PORT is not set in .env file")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Printf("DATABASE_URL is not set in .env file")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Printf("JWT_SECRET is not set in .env file")
	}

	jwtIssuer := os.Getenv("JWT_ISSUER")
	if jwtIssuer == "" {
		log.Printf("JWT_ISSUER is not set in .env file")
	}

	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	sqlDB.SetMaxOpenConns(100)                // Maximum number of open connections
	sqlDB.SetMaxIdleConns(25)                 // Maximum number of idle connections
	sqlDB.SetConnMaxLifetime(5 * time.Minute) // Maximum lifetime of a connection
	sqlDB.SetConnMaxIdleTime(3 * time.Minute) // Maximum idle time of a connection

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	queries := db.New(sqlDB)

	showRepo := pgrepo.NewShowRepository(queries)
	userRepo := pgrepo.NewUserRepository(queries)

	jwtSvc := services.NewJWTService(jwtSecret, jwtIssuer)
	passSvc := services.NewBcryptHasher(0)
	showSvc := app.NewShowService(showRepo)
	userSvc := app.NewUserService(userRepo, passSvc, jwtSvc)
	authMW := api.NewAuthMiddleware(jwtSvc)

	cmsHandler := api.NewCMSHandler(*showSvc)
	userHandler := api.NewUserHandler(*userSvc)
	discoveryHandler := api.NewDiscoveryHandler(showSvc)

	router := api.NewRouter(api.RouterDeps{
		AuthMW:    authMW,
		CMS:       cmsHandler,
		Users:     userHandler,
		Discovery: discoveryHandler,
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("HTTP server listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
