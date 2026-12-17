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
	"github.com/mohiramansurovna/hotels/backend/internal/application/chat"
	"github.com/mohiramansurovna/hotels/backend/internal/application/identity"
	"github.com/mohiramansurovna/hotels/backend/internal/application/order"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/cognito"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/gemini"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/repositories"
	infratools "github.com/mohiramansurovna/hotels/backend/internal/infrastructure/tools"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/controllers"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/middleware"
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

	//IDENTITY
	provider, err := cognito.NewIdentityProvider(ctx, cognito.Config{
		Endpoint: os.Getenv("COGNITO_ENDPOINT"),
		Issuer:   os.Getenv("COGNITO_ISSUER"),
		JWKSURL:  os.Getenv("COGNITO_JWKS_URL"),
		ClientID: os.Getenv("COGNITO_CLIENT_ID"),
	})
	if err != nil {
		log.Fatal(err)
	}
	usersRepo := repositories.NewUsersRepository(pool)

	identityService := identity.NewService(provider, usersRepo)
	identityController := controllers.NewIdentityController(identityService, middleware.Auth(provider))

	//BOOKING
	bookingsRepo := repositories.NewBookingsRepository(pool)
	createBookTxRunner := db.NewTxRunner(pool)

	createBookingUseCase := booking.NewCreateBookingUseCase(roomsRepo, bookingsRepo, usersRepo, createBookTxRunner)
	cancelBookingUseCase := booking.NewCancelBookingUseCase(bookingsRepo, roomsRepo, usersRepo, createBookTxRunner)
	bookingService := booking.NewBookingService(bookingsRepo, usersRepo)
	bookingsController := controllers.NewBookingsController(createBookingUseCase, cancelBookingUseCase, bookingService, middleware.Auth(provider))

	//ORDERS
	ordersRepo := repositories.NewOrdersRepository(pool)
	createOrderTxRunner := db.NewTxRunner(pool)
	createOrderUseCase := order.NewCreateOrderUseCase(ordersRepo, usersRepo, bookingsRepo, createOrderTxRunner)
	ordersService := order.NewOrdersService(ordersRepo, usersRepo)
	ordersController := controllers.NewOrdersController(createOrderUseCase, ordersService, middleware.Auth(provider))

	//CHAT
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		log.Fatal("GEMINI_API_KEY is not set")
	}
	toolRegistry := infratools.NewRegistry(
		infratools.NewSearchHotelsTool(catalogService),
		infratools.NewGetHotelDetailsTool(catalogService),
		infratools.NewCheckAvailabilityTool(catalogService),
		infratools.NewCreateBookingTool(createBookingUseCase),
		infratools.NewCreateOrderTool(createOrderUseCase),
		infratools.NewGetMyBookingsTool(bookingService),
		infratools.NewCancelBookingTool(cancelBookingUseCase),
	)
	llmClient, err := gemini.NewClient(ctx, geminiAPIKey, os.Getenv("GEMINI_MODEL"), toolRegistry.Definitions())
	if err != nil {
		log.Fatal(err)
	}
	chatsRepo := repositories.NewChatsRepository(pool)
	chatsService := chat.NewChatsService(chatsRepo, usersRepo)
	sendMessageTxRunner := db.NewTxRunner(pool)
	sendMessageUseCase := chat.NewSendMessageUseCase(chatsRepo, usersRepo, llmClient, toolRegistry, sendMessageTxRunner)
	chatController := controllers.NewChatController(sendMessageUseCase, chatsService, middleware.Auth(provider))

	srv := &http.Server{
		Addr:              ":" + os.Getenv("APP_PORT"),
		Handler:           newRouter(healthController, catalogController, bookingsController, identityController, chatController, ordersController),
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

func newRouter(hc *controllers.HealthController, cc *controllers.CatalogController, bc *controllers.BookingsController, ic *controllers.IdentityController, chc *controllers.ChatController, oc *controllers.OrdersController) *http.ServeMux {
	mux := http.NewServeMux()
	cc.Routes(mux)
	hc.Routes(mux)
	bc.Routes(mux)
	ic.Routes(mux)
	chc.Routes(mux)
	oc.Routes(mux)
	return mux
}
