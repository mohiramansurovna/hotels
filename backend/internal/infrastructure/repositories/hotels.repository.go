package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/mappers"
)

type HotelsRepository struct {
	pool *pgxpool.Pool
}

var _ hotels.IRepository = (*HotelsRepository)(nil)

func NewHotelsRepository(pool *pgxpool.Pool) *HotelsRepository {
	return &HotelsRepository{pool: pool}
}

func (r *HotelsRepository) FindById(ctx context.Context, id string) (hotels.Hotel, error) {
	q := `SELECT * FROM hotels WHERE id=$1`

	rows, err := r.pool.Query(ctx, q, id)
	if err != nil {
		return hotels.Hotel{}, err
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[hotelRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return hotels.Hotel{}, hotels.ErrNotFound
	}
	if err != nil {
		return hotels.Hotel{}, err
	}

	return toHotelDomain(row)
}
func (r *HotelsRepository) Search(ctx context.Context, f hotels.SearchFilters) (hotels.SearchResultWithPagination, error) {
	rows, err := r.pool.Query(ctx, searchQuery, f.City, f.CheckInTime, f.CheckOutTime, f.CapacityAdults, f.CapacityChildren, f.MaxPricePerNight, f.HotelAmenities, f.RoomAmenities, f.Page, f.Limit)
	if err != nil {
		return hotels.SearchResultWithPagination{}, err
	}

	searchRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[searchResultRow])
	if err != nil {
		return hotels.SearchResultWithPagination{}, err
	}

	return toSearchResultWithPaginationDomain(searchRows, f.Page, f.Limit)
}

type hotelRow struct {
	ID           pgtype.UUID `db:"id"`
	Name         string      `db:"name"`
	City         string      `db:"city"`
	Address      string      `db:"address"`
	Stars        int16       `db:"stars"`
	Description  string      `db:"description"`
	Amenities    []string    `db:"amenities"`
	Photos       []string    `db:"photos"`
	CheckInTime  pgtype.Time `db:"check_in_time"`
	CheckOutTime pgtype.Time `db:"check_out_time"`
	CreatedAt    time.Time   `db:"created_at"`
	UpdatedAt    time.Time   `db:"updated_at"`
}

func toHotelDomain(r hotelRow) (hotels.Hotel, error) {
	checkInTime, err := mappers.ToDomainFromRow(r.CheckInTime)
	if err != nil {
		return hotels.Hotel{}, err
	}
	checkOutTime, err := mappers.ToDomainFromRow(r.CheckOutTime)
	if err != nil {
		return hotels.Hotel{}, err
	}

	return hotels.Hotel{
		ID:           r.ID.String(),
		Name:         r.Name,
		City:         r.City,
		Address:      r.Address,
		Stars:        r.Stars,
		Description:  r.Description,
		Amenities:    r.Amenities,
		Photos:       r.Photos,
		CheckInTime:  checkInTime,
		CheckOutTime: checkOutTime,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}, nil
}

type searchResultRow struct {
	HotelID          pgtype.UUID `db:"hotel_id"`
	HotelName        string      `db:"hotel_name"`
	City             string      `db:"city"`
	Address          string      `db:"address"`
	Stars            int16       `db:"stars"`
	Description      string      `db:"description"`
	HotelAmenities   []string    `db:"hotel_amenities"`
	HotelPhotos      []string    `db:"hotel_photos"`
	CheckInTime      pgtype.Time `db:"check_in_time"`
	CheckOutTime     pgtype.Time `db:"check_out_time"`
	RoomID           pgtype.UUID `db:"room_type_id"`
	RoomName         string      `db:"room_type_name"`
	CapacityAdults   int         `db:"capacity_adults"`
	CapacityChildren int         `db:"capacity_children"`
	AreaSqm          int         `db:"area_sqm"`
	Beds             string      `db:"beds"`
	RoomAmenities    []string    `db:"room_amenities"`
	RoomPhotos       []string    `db:"room_photos"`
	PricePerNight    int64       `db:"price_per_night"`
	TotalPrice       int64       `db:"total_price"`
	TotalHotels      int64       `db:"total_hotels"`
}

func toSearchResultWithPaginationDomain(
	rows []searchResultRow,
	page int,
	limit int,
) (hotels.SearchResultWithPagination, error) {

	result := make([]hotels.SearchHotelResult, 0)
	hotelIndexes := make(map[pgtype.UUID]int)

	var totalResults int64

	if len(rows) > 0 {
		totalResults = rows[0].TotalHotels
	}

	for _, row := range rows {
		hotelIndex, exists := hotelIndexes[row.HotelID]

		if exists {
			result[hotelIndex].Rooms = append(
				result[hotelIndex].Rooms,
				hotels.SearchRoomResult{
					ID:               row.RoomID.String(),
					Name:             row.RoomName,
					CapacityAdults:   row.CapacityAdults,
					CapacityChildren: row.CapacityChildren,
					AreaSqm:          row.AreaSqm,
					Beds:             row.Beds,
					Amenities:        row.RoomAmenities,
					Photos:           row.RoomPhotos,
					PricePerNight:    row.PricePerNight,
					TotalPrice:       row.TotalPrice,
				},
			)
			continue
		}

		hotelIndexes[row.HotelID] = len(result)

		checkInTime, err := mappers.ToDomainFromRow(row.CheckInTime)
		if err != nil {
			return hotels.SearchResultWithPagination{}, err
		}
		checkOutTime, err := mappers.ToDomainFromRow(row.CheckOutTime)
		if err != nil {
			return hotels.SearchResultWithPagination{}, err
		}
		result = append(result, hotels.SearchHotelResult{
			ID:           row.HotelID.String(),
			Name:         row.HotelName,
			City:         row.City,
			Address:      row.Address,
			Stars:        row.Stars,
			Description:  row.Description,
			Amenities:    row.HotelAmenities,
			Photos:       row.HotelPhotos,
			CheckInTime:  checkInTime,
			CheckOutTime: checkOutTime,
			Rooms: []hotels.SearchRoomResult{
				{
					ID:               row.RoomID.String(),
					Name:             row.RoomName,
					CapacityAdults:   row.CapacityAdults,
					CapacityChildren: row.CapacityChildren,
					AreaSqm:          row.AreaSqm,
					Beds:             row.Beds,
					Amenities:        row.RoomAmenities,
					Photos:           row.RoomPhotos,
					PricePerNight:    row.PricePerNight,
					TotalPrice:       row.TotalPrice,
				},
			},
		})
	}

	totalPages := 0

	if limit > 0 {
		totalPages = int((totalResults + int64(limit) - 1) / int64(limit))
	}

	return hotels.SearchResultWithPagination{
		Items:        result,
		Page:         page,
		TotalPages:   totalPages,
		TotalResults: totalResults,
	}, nil
}

var searchQuery = `
WITH available AS (
    SELECT r.id, r.hotel_id
    FROM room_types r
    JOIN hotels h ON h.id = r.hotel_id
    LEFT JOIN room_type_inventory i
        ON i.room_type_id = r.id
       AND ($2::date IS NULL OR i.date >= $2::date)
       AND ($3::date IS NULL OR i.date < $3::date)
    WHERE ($1 = '' OR h.city = $1)
      AND h.amenities @> COALESCE($7::text[], '{}'::text[])
      AND r.capacity_adults >= $4
      AND r.capacity_children >= $5
      AND ($6 <= 0 OR r.price_per_night <= $6)
      AND r.amenities @> COALESCE($8::text[], '{}'::text[])
    GROUP BY r.id, r.hotel_id
    HAVING (
        $2::date IS NULL AND $3::date IS NULL
    )
    OR (
        $2::date IS NOT NULL
        AND $3::date IS NOT NULL
        AND $3::date > $2::date
        AND COUNT(i.date) = ($3::date - $2::date)
        AND MIN(i.total_inventory - i.total_reserved) >= 1
    )
),
page AS (
    SELECT
        h.id,
        h.stars,
        COUNT(*) OVER () AS total_hotels
    FROM hotels h
    WHERE EXISTS (
        SELECT 1
        FROM available a
        WHERE a.hotel_id = h.id
    )
    ORDER BY h.stars DESC, h.id
    LIMIT $10
    OFFSET ($9 - 1) * $10
)
SELECT
    h.id AS hotel_id,
    h.name AS hotel_name,
    h.city,
    h.address,
    h.stars,
    h.description,
    h.amenities AS hotel_amenities,
    h.photos AS hotel_photos,
    h.check_in_time,
    h.check_out_time,
    r.id AS room_type_id,
    r.name AS room_type_name,
    r.capacity_adults,
    r.capacity_children,
    r.area_sqm,
    r.beds,
    r.amenities AS room_amenities,
    r.photos AS room_photos,
    r.price_per_night,
    CASE
        WHEN $2::date IS NOT NULL AND $3::date IS NOT NULL
        THEN ($3::date - $2::date) * r.price_per_night
        ELSE 0
    END AS total_price,
    p.total_hotels
FROM page p
JOIN hotels h ON h.id = p.id
JOIN available a ON a.hotel_id = h.id
JOIN room_types r ON r.id = a.id
ORDER BY p.stars DESC, h.id, total_price;
`
