package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type HotelSeed struct {
	Name         string
	City         string
	Address      string
	Stars        int16
	Description  string
	Amenities    []string
	Photos       []string
	CheckInTime  string
	CheckOutTime string
	Rooms        []RoomSeed
}

type RoomSeed struct {
	Name             string
	CapacityAdults   int16
	CapacityChildren int16
	AreaSqm          int
	Beds             string
	Amenities        []string
	Photos           []string
	PricePerNight    int64
	TotalInventory   int
	TotalReserved    int
}

var hotels = []HotelSeed{
	{
		Name:         "Grand Tashkent Hotel",
		City:         "Tashkent",
		Address:      "Amir Temur Avenue 15",
		Stars:        5,
		Description:  "Luxury hotel in central Tashkent.",
		Amenities:    []string{"wifi", "pool", "parking", "gym", "restaurant"},
		Photos:       []string{"https://example.com/grand-tashkent.jpg"},
		CheckInTime:  "14:00",
		CheckOutTime: "12:00",
		Rooms: []RoomSeed{
			{"Standard Room", 2, 0, 28, "1 double bed", []string{"wifi", "air_conditioning"}, nil, 800000, 10, 2},
			{"Deluxe Room", 2, 1, 40, "1 king bed", []string{"wifi", "air_conditioning", "minibar", "breakfast"}, nil, 1200000, 5, 1},
			{"Family Suite", 3, 2, 65, "2 double beds", []string{"wifi", "air_conditioning", "kitchen", "breakfast"}, nil, 1800000, 3, 0},
		},
	},
	{
		Name:         "City Center Hotel",
		City:         "Tashkent",
		Address:      "Shota Rustaveli Street 42",
		Stars:        4,
		Description:  "Comfortable hotel near the city center.",
		Amenities:    []string{"wifi", "parking", "restaurant"},
		Photos:       []string{"https://example.com/city-center.jpg"},
		CheckInTime:  "13:00",
		CheckOutTime: "11:00",
		Rooms: []RoomSeed{
			{"Single Room", 1, 0, 20, "1 single bed", []string{"wifi", "air_conditioning"}, nil, 400000, 8, 1},
			{"Double Room", 2, 0, 30, "1 double bed", []string{"wifi", "air_conditioning", "breakfast"}, nil, 650000, 6, 2},
			{"Suite", 2, 1, 50, "1 king bed", []string{"wifi", "minibar", "breakfast"}, nil, 950000, 4, 0},
		},
	},
	{
		Name:         "Samarkand Palace",
		City:         "Samarkand",
		Address:      "Registan Street 10",
		Stars:        5,
		Description:  "Premium hotel near historical landmarks.",
		Amenities:    []string{"wifi", "pool", "spa", "parking"},
		Photos:       []string{"https://example.com/samarkand-palace.jpg"},
		CheckInTime:  "14:00",
		CheckOutTime: "12:00",
		Rooms: []RoomSeed{
			{"Standard Room", 2, 0, 25, "1 double bed", []string{"wifi", "air_conditioning"}, nil, 700000, 10, 1},
			{"Premium Room", 2, 1, 38, "1 king bed", []string{"wifi", "breakfast", "minibar"}, nil, 1100000, 5, 1},
			{"Royal Suite", 3, 2, 70, "2 king beds", []string{"wifi", "breakfast", "kitchen"}, nil, 2000000, 2, 0},
		},
	},
	{
		Name:         "Bukhara Heritage Hotel",
		City:         "Bukhara",
		Address:      "Old City Street 7",
		Stars:        3,
		Description:  "Traditional hotel in the old city.",
		Amenities:    []string{"wifi", "restaurant"},
		Photos:       []string{"https://example.com/bukhara-heritage.jpg"},
		CheckInTime:  "15:00",
		CheckOutTime: "11:00",
		Rooms: []RoomSeed{
			{"Economy Room", 1, 0, 18, "1 single bed", []string{"wifi"}, nil, 250000, 8, 1},
			{"Standard Room", 2, 0, 26, "1 double bed", []string{"wifi", "air_conditioning"}, nil, 400000, 6, 0},
			{"Family Room", 2, 2, 42, "2 double beds", []string{"wifi", "air_conditioning", "breakfast"}, nil, 650000, 3, 1},
		},
	},
}

func main() {
	ctx := context.Background()
	loadEnv()

	connectionString := os.Getenv("DB_URL")
	if connectionString == "" {
		log.Fatal("DB_URL is not set")
	}

	pool, err := pgxpool.New(ctx, connectionString)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}

	if err := seed(ctx, pool); err != nil {
		log.Fatal(err)
	}
	log.Println("Database seeded successfully")
}

func seed(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Panic("rollback failed", "err", err)
		}
	}()

	// Clears existing hotel data and dependent room/inventory records.
	_, err = tx.Exec(ctx, `
		TRUNCATE TABLE room_type_inventory, room_types, hotels
		CASCADE
	`)
	if err != nil {
		return err
	}

	startDate := time.Now().UTC().Truncate(24 * time.Hour)
	endDate := startDate.AddDate(1, 0, 0)

	for _, hotel := range hotels {
		var hotelID string

		err := tx.QueryRow(ctx, `
			INSERT INTO hotels (
				name, city, address, stars, description,
				amenities, photos, check_in_time, check_out_time
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id
		`,
			hotel.Name,
			hotel.City,
			hotel.Address,
			hotel.Stars,
			hotel.Description,
			hotel.Amenities,
			hotel.Photos,
			hotel.CheckInTime,
			hotel.CheckOutTime,
		).Scan(&hotelID)

		if err != nil {
			return fmt.Errorf("insert hotel %q: %w", hotel.Name, err)
		}

		for _, room := range hotel.Rooms {
			var roomID string

			err := tx.QueryRow(ctx, `
				INSERT INTO room_types (
					hotel_id, name, capacity_adults, capacity_children,
					area_sqm, beds, amenities, photos, price_per_night
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				RETURNING id
			`,
				hotelID,
				room.Name,
				room.CapacityAdults,
				room.CapacityChildren,
				room.AreaSqm,
				room.Beds,
				room.Amenities,
				room.Photos,
				room.PricePerNight,
			).Scan(&roomID)

			if err != nil {
				return fmt.Errorf("insert room %q: %w", room.Name, err)
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO room_type_inventory (
					room_type_id, date, total_inventory, total_reserved
				)
				SELECT $1, d::date, $2, $3
				FROM generate_series(
					$4::date,
					$5::date,
					INTERVAL '1 day'
				) AS d
			`,
				roomID,
				room.TotalInventory,
				room.TotalReserved,
				startDate,
				endDate,
			)

			if err != nil {
				return fmt.Errorf("insert inventory for %q: %w", room.Name, err)
			}
		}
	}

	return tx.Commit(ctx)
}

func loadEnv() {
	for _, p := range []string{".env", "../.env", "../../.env", "../../../.env"} {
		if err := godotenv.Load(p); err == nil {
			return
		}
	}
}
