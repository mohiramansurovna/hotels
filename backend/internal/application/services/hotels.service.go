package services

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
)

type HotelsService struct {
	hotelsRepo hotels.IRepository
}

func NewHotelsService(hotelsRepo hotels.IRepository) *HotelsService {
	return &HotelsService{hotelsRepo: hotelsRepo}
}

func (s *HotelsService) FindById(ctx context.Context, id string) (hotels.Hotel, error) {
	//get from hotels + rooms return

	hotel, err := s.hotelsRepo.FindById(ctx, id)
	return hotel, err
}
