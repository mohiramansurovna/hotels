package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/mohiramansurovna/hotels/backend/internal/application/booking"
	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/repositories"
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

	//HEALTH
	healthController := controllers.NewHeealthController(pool)

	//CATALOG
	hotelsRepo := repositories.NewHotelsRepository(pool)
	roomsRepo := repositories.NewRoomsRepository(pool)

	catalogService := catalog.NewCatalogService(hotelsRepo, roomsRepo)
	catalogController := controllers.NewCatalogController(catalogService)

	//BOOKING
	bookingsRepo := repositories.NewBookingsRepository(pool)
	createBookTxRunner := db.NewTxRunner(pool)

	createBookingUseCase := booking.NewCreateBookingUseCase(roomsRepo, bookingsRepo, createBookTxRunner)
	bookingService := booking.NewBookingService(bookingsRepo)
	bookingsController := controllers.NewBookingsController(createBookingUseCase, bookingService)

	srv := &http.Server{
		Addr:              ":" + os.Getenv("APP_PORT"),
		Handler:           newRouter(healthController, catalogController, bookingsController),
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

func newRouter(hc *controllers.HealthController, cc *controllers.CatalogController, bc *controllers.BookingsController) *http.ServeMux {
	mux := http.NewServeMux()
	cc.Routes(mux)
	hc.Routes(mux)
	bc.Routes(mux)
	return mux
}
