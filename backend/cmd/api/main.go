package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/controllers"
)

func main() {
	loadEnv()

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL is not set")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	healthController := controllers.NewHeealthController(pool)

	srv := &http.Server{
		Addr:              ":" + os.Getenv("APP_PORT"),
		Handler:           newRouter(healthController),
		ReadHeaderTimeout: time.Second * 5,
	}

	log.Printf("Server started listening on port %v", os.Getenv("APP_PORT"))
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)

	}
}

func loadEnv() {
	for _, p := range []string{".env", "../.env", "../../.env", "../../../.env"} {
		if err := godotenv.Load(p); err == nil {
			return
		}
	}
}

func newRouter(hc *controllers.HealthController) *http.ServeMux {
	mux := http.NewServeMux()
	hc.Routes(mux)
	return mux
}
