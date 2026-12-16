package catalog

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
)

type CatalogService struct {
	hotelsRepo hotels.IRepository
	roomsRepo  rooms.IRepository
}

func NewCatalogService(hotelsRepo hotels.IRepository, roomsRepo rooms.IRepository) *CatalogService {
	return &CatalogService{hotelsRepo: hotelsRepo, roomsRepo: roomsRepo}
}

func (s *CatalogService) FindById(ctx context.Context, id string) (hotels.Hotel, []rooms.Room, error) {

	hotel, err := s.hotelsRepo.FindById(ctx, id)
	if err != nil {
		return hotels.Hotel{}, []rooms.Room{}, err
	}

	hotelRooms, err := s.roomsRepo.ListByHotelID(ctx, hotel.ID)
	if err != nil {
		return hotels.Hotel{}, []rooms.Room{}, err
	}

	return hotel, hotelRooms, nil
}

func (s *CatalogService) Search(ctx context.Context, f hotels.SearchFilters) (hotels.SearchResultWithPagination, error) {
	if err := f.Validate(); err != nil {
		return hotels.SearchResultWithPagination{}, err
	}
	return s.hotelsRepo.Search(ctx, f)
}
