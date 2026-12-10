package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

func main() {
	ctx := context.Background()
	pool, err := db.Connect(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:              os.Getenv("APP_PORT"),
		Handler:           newRouter(pool),
		ReadHeaderTimeout: time.Second * 5,
	}

	log.Printf("Server started listenning on port%v", os.Getenv("APP_PORT"))
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)

	}
	//create repo, service(tx runners) , controllers, mux handler, srv -> listen
}

func newRouter(db *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()
	log.Print(int(db.Config().MaxConns))
	return mux
}
