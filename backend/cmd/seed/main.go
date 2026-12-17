package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	ID           string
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
	ID               string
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

type CitySeed struct {
	Name        string
	PriceFactor int
	Highlight   string
	Streets     []string
}

var seedCities = []CitySeed{
	{"Tashkent", 115, "the lively capital", []string{"Amir Temur Avenue", "Shota Rustaveli Street", "Afrosiyob Street", "Mustaqillik Avenue", "Buyuk Ipak Yuli Street"}},
	{"Samarkand", 110, "the historic Registan district", []string{"Registan Street", "University Boulevard", "Bobur Mirzo Street", "Dahbed Street", "Rudaki Street"}},
	{"Bukhara", 100, "the old town and Lyabi-Hauz", []string{"Eshoni Pir Street", "Bakhowuddin Naqshband Street", "Mekhtar Anbar Street", "Samarkand Street", "Gijduvon Street"}},
	{"Khiva", 95, "the walled city of Itchan Kala", []string{"Pahlavon Mahmud Street", "Islam Khodja Street", "Kalta Minor Street", "Khanqa Street", "A. Boltaev Street"}},
	{"Nukus", 85, "the city center and Savitsky Museum", []string{"Dosnazarov Street", "Karakalpakstan Street", "A. Shamuratov Street", "Ernazar Alakoz Street", "Berdaq Street"}},
	{"Andijan", 90, "Andijan's central parks and markets", []string{"Navoi Avenue", "Mustaqillik Street", "Bobur Avenue", "Cho'lpon Avenue", "Mashrab Street"}},
	{"Fergana", 95, "Fergana's tree-lined central avenues", []string{"Mustaqillik Street", "Al-Farg'oniy Street", "Murabbiylar Street", "Sayilgoh Street", "Yuksalish Street"}},
	{"Namangan", 90, "Namangan's gardens and historic center", []string{"Boburshoh Street", "Uychi Street", "Istiqlol Street", "Chorsu Street", "Nodira Street"}},
	{"Qarshi", 85, "the old city and Kashkadarya riverfront", []string{"Mustaqillik Avenue", "Nasaf Street", "Amir Temur Street", "I.Karimov Street", "Bunyodkor Street"}},
	{"Termez", 85, "the archaeological sites around ancient Termez", []string{"Al-Termiziy Street", "Fayoztepa Street", "Hakim Termiziy Street", "At-Termiziy Avenue", "Istiqlol Street"}},
	{"Urgench", 90, "Urgench's central bazaar and avenues", []string{"Al-Khorezmi Street", "Pahlavon Mahmud Street", "Mustaqillik Street", "Tinchlik Street", "Yoshlik Street"}},
	{"Jizzakh", 85, "the foothills and central Jizzakh", []string{"Sharof Rashidov Avenue", "Mustaqillik Street", "Sayiljoyi Street", "Istiqlol Street", "Dustlik Street"}},
	{"Gulistan", 80, "the quiet center of Syrdarya region", []string{"Saykhun Street", "Istiqlol Street", "Mustaqillik Avenue", "Navruz Street", "Bunyodkor Street"}},
	{"Navoi", 90, "Navoi's parks and business district", []string{"Galaba Street", "Memor Street", "Navoiy Avenue", "Istiqlol Street", "Khalklar Dustligi Avenue"}},
	{"Kokand", 90, "the historic palace district of Kokand", []string{"Turkestan Street", "Istiklol Street", "Amir Temur Street", "Charxiy Street", "Muqimiy Street"}},
	{"Margilan", 85, "Margilan's silk workshops and old town", []string{"Mustaqillik Street", "Ipak Yuli Street", "Burhoniddin Margiloniy Street", "Atlas Street", "Yangi Hayot Street"}},
	{"Shahrisabz", 90, "the heritage sites of old Shahrisabz", []string{"Ipak Yuli Street", "Shahrisabz Street", "Amir Temur Avenue", "Kesh Street", "Oqsaroy Street"}},
	{"Chirchiq", 85, "the riverside parks and central Chirchiq", []string{"Amir Temur Street", "Navoiy Street", "Istiqlol Street", "Mustaqillik Avenue", "Obod Street"}},
	{"Angren", 80, "the mountain foothills and Angren center", []string{"Furqat Street", "Navoiy Avenue", "Mustaqillik Street", "Istiqlol Street", "Yangi Angren Street"}},
	{"Yangiyul", 80, "the orchards and markets around Yangiyul", []string{"Samarqand Street", "Toshkent Street", "Mustaqillik Street", "Navoiy Street", "Istiqlol Avenue"}},
}

var hotelBrands = []string{
	"Silk Road", "Orient Star", "Zarafshan", "Caravan", "Grand Avenue",
	"Garden Plaza", "Registan", "Sogdiana", "Amir Temur", "Royal Garden",
	"Navruz", "Samarqand", "Khorezm", "Atlas", "Afrosiyob",
	"Comfort House", "Meridian", "Panorama", "City Park", "Arkanchi",
	"Old Town", "Laziz", "Ramada", "Central Palace", "Minor",
	"Golden Valley", "Ipak Yuli", "Shahristan", "Turon", "Asia",
	"Chinor", "Safar", "Munis", "Bibi Khanum", "Aksaray",
	"Jannat", "Sultan", "Rohat", "Malika", "Diyor",
	"Bahor", "Yasmin", "Orom", "Sahro", "Anor",
	"Bek", "Grand", "Elite", "Siyavush", "Dunyo",
}

var roomTypes = []RoomSeed{
	{Name: "Economy Single", CapacityAdults: 1, AreaSqm: 18, Beds: "1 single bed", Amenities: []string{"wifi", "air_conditioning"}, PricePerNight: 240_000, TotalInventory: 8},
	{Name: "Standard Double", CapacityAdults: 2, AreaSqm: 25, Beds: "1 double bed", Amenities: []string{"wifi", "air_conditioning"}, PricePerNight: 360_000, TotalInventory: 10},
	{Name: "Superior Twin", CapacityAdults: 2, AreaSqm: 30, Beds: "2 single beds", Amenities: []string{"wifi", "air_conditioning", "desk"}, PricePerNight: 480_000, TotalInventory: 7},
	{Name: "Deluxe King", CapacityAdults: 2, CapacityChildren: 1, AreaSqm: 38, Beds: "1 king bed", Amenities: []string{"wifi", "air_conditioning", "minibar", "breakfast"}, PricePerNight: 650_000, TotalInventory: 5},
	{Name: "Family Room", CapacityAdults: 2, CapacityChildren: 2, AreaSqm: 48, Beds: "1 double bed and 2 single beds", Amenities: []string{"wifi", "air_conditioning", "breakfast"}, PricePerNight: 820_000, TotalInventory: 4},
	{Name: "Executive Suite", CapacityAdults: 3, CapacityChildren: 1, AreaSqm: 62, Beds: "1 king bed and 1 sofa bed", Amenities: []string{"wifi", "air_conditioning", "minibar", "breakfast", "living_area"}, PricePerNight: 1_150_000, TotalInventory: 3},
}

var hotelPhotos = []string{
	"https://images.unsplash.com/photo-1566073771259-6a8506099945",
	"https://images.unsplash.com/photo-1542314831-068cd1dbfeeb",
	"https://images.unsplash.com/photo-1564501049412-61c2a3083791",
	"https://images.unsplash.com/photo-1571896349842-33c89424de2d",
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

func generateHotels() []HotelSeed {
	hotels := make([]HotelSeed, 0, 1000)
	for cityIndex, city := range seedCities {
		for hotelIndex := 0; hotelIndex < 50; hotelIndex++ {
			sequence := cityIndex*50 + hotelIndex
			stars := int16(1 + (sequence*7+cityIndex*3)%5)
			roomCount := 2 + sequence%5
			checkIn := []string{"14:00", "15:00", "13:00"}[sequence%3]
			checkOut := []string{"11:00", "12:00"}[sequence%2]
			hotel := HotelSeed{
				ID:           stableUUID(fmt.Sprintf("hotel/%04d", sequence)),
				Name:         fmt.Sprintf("%s %s Hotel", hotelBrands[hotelIndex], city.Name),
				City:         city.Name,
				Address:      fmt.Sprintf("%s %d", city.Streets[hotelIndex%len(city.Streets)], 3+(hotelIndex*7)%180),
				Stars:        stars,
				Description:  fmt.Sprintf("A %s stay near %s, with attentive service and easy access to local dining and attractions.", []string{"welcoming", "well-appointed", "family-friendly", "comfortable", "stylish"}[sequence%5], city.Highlight),
				Amenities:    hotelAmenities(stars, sequence),
				Photos:       []string{hotelPhotos[sequence%len(hotelPhotos)]},
				CheckInTime:  checkIn,
				CheckOutTime: checkOut,
				Rooms:        make([]RoomSeed, roomCount),
			}

			for roomIndex := 0; roomIndex < roomCount; roomIndex++ {
				room := roomTypes[roomIndex]
				room.ID = stableUUID(fmt.Sprintf("hotel/%04d/room/%d", sequence, roomIndex))
				room.Photos = []string{}
				room.PricePerNight = room.PricePerNight * int64(city.PriceFactor) / 100
				room.PricePerNight = room.PricePerNight * int64(80+int(stars)*10) / 100
				room.TotalInventory = 3 + (sequence+roomIndex*3)%10
				room.TotalReserved = (sequence + roomIndex) % (room.TotalInventory + 1)
				hotel.Rooms[roomIndex] = room
			}
			hotels = append(hotels, hotel)
		}
	}
	return hotels
}

func hotelAmenities(stars int16, sequence int) []string {
	amenities := []string{"wifi", "air_conditioning"}
	if sequence%3 != 0 {
		amenities = append(amenities, "parking")
	}
	if stars >= 3 {
		amenities = append(amenities, "restaurant")
	}
	if stars >= 4 {
		amenities = append(amenities, "gym")
	}
	if stars == 5 {
		amenities = append(amenities, "pool", "spa")
	}
	return amenities
}

func stableUUID(key string) string {
	sum := sha256.Sum256([]byte("hotels-seed-v1/" + key))
	id := hex.EncodeToString(sum[:16])
	id = id[:12] + "8" + id[13:]
	variant := "89ab"[sum[8]>>6]
	id = id[:16] + string(variant) + id[17:]
	return fmt.Sprintf("%s-%s-%s-%s-%s", id[:8], id[8:12], id[12:16], id[16:20], id[20:32])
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

	startDate := time.Now().UTC().Truncate(24 * time.Hour)
	endDate := startDate.AddDate(1, 0, 0)

	for _, hotel := range generateHotels() {
		_, err := tx.Exec(ctx, `
			INSERT INTO hotels (
				id, name, city, address, stars, description,
				amenities, photos, check_in_time, check_out_time
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				city = EXCLUDED.city,
				address = EXCLUDED.address,
				stars = EXCLUDED.stars,
				description = EXCLUDED.description,
				amenities = EXCLUDED.amenities,
				photos = EXCLUDED.photos,
				check_in_time = EXCLUDED.check_in_time,
				check_out_time = EXCLUDED.check_out_time
		`,
			hotel.ID,
			hotel.Name,
			hotel.City,
			hotel.Address,
			hotel.Stars,
			hotel.Description,
			hotel.Amenities,
			hotel.Photos,
			hotel.CheckInTime,
			hotel.CheckOutTime,
		)
		if err != nil {
			return fmt.Errorf("upsert hotel %q: %w", hotel.Name, err)
		}

		for _, room := range hotel.Rooms {
			_, err := tx.Exec(ctx, `
				INSERT INTO room_types (
					id, hotel_id, name, capacity_adults, capacity_children,
					area_sqm, beds, amenities, photos, price_per_night
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
				ON CONFLICT (id) DO UPDATE SET
					hotel_id = EXCLUDED.hotel_id,
					name = EXCLUDED.name,
					capacity_adults = EXCLUDED.capacity_adults,
					capacity_children = EXCLUDED.capacity_children,
					area_sqm = EXCLUDED.area_sqm,
					beds = EXCLUDED.beds,
					amenities = EXCLUDED.amenities,
					photos = EXCLUDED.photos,
					price_per_night = EXCLUDED.price_per_night
			`,
				room.ID,
				hotel.ID,
				room.Name,
				room.CapacityAdults,
				room.CapacityChildren,
				room.AreaSqm,
				room.Beds,
				room.Amenities,
				room.Photos,
				room.PricePerNight,
			)
			if err != nil {
				return fmt.Errorf("upsert room %q at %q: %w", room.Name, hotel.Name, err)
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
				ON CONFLICT (room_type_id, date) DO UPDATE SET
					total_inventory = GREATEST(room_type_inventory.total_reserved, EXCLUDED.total_inventory)
			`,
				room.ID,
				room.TotalInventory,
				room.TotalReserved,
				startDate,
				endDate,
			)
			if err != nil {
				return fmt.Errorf("upsert inventory for %q at %q: %w", room.Name, hotel.Name, err)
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
