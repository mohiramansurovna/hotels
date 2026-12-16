package controllers

import (
	"errors"
	"net/http"

	"github.com/mohiramansurovna/hotels/backend/internal/application/catalog"
	"github.com/mohiramansurovna/hotels/backend/internal/core/hotels"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/dtos"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/httputils"
	"github.com/mohiramansurovna/hotels/backend/internal/interface/presenters"
)

type CatalogController struct {
	catalogService *catalog.CatalogService
}

func NewCatalogController(catalogService *catalog.CatalogService) *CatalogController {
	return &CatalogController{catalogService: catalogService}
}

func (c *CatalogController) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /catalog/", c.search)
	mux.HandleFunc("GET /catalog/{id}", c.findById)

}

func (c *CatalogController) findById(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	hotel, hotelRooms, err := c.catalogService.FindById(r.Context(), id)
	if err != nil {
		httputils.WriteJson(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	}
	httputils.WriteJson(w, http.StatusOK, presenters.PresentHotel(hotel, hotelRooms))
}

func (c *CatalogController) search(w http.ResponseWriter, r *http.Request) {
	query, err := dtos.SearchHotelsQueryFromValues(r.URL.Query())
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}
	filters, err := query.ToFilters()
	if err != nil {
		httputils.WriteValidationError(w, err)
		return
	}

	result, err := c.catalogService.Search(r.Context(), filters)
	if err != nil {
		if errors.Is(err, hotels.ErrInvalidSearchFilters) {
			httputils.WriteValidationError(w, err)
			return
		}
		httputils.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	httputils.WriteJson(w, http.StatusOK, presenters.PresentSearchHotelResultWithPagination(result))
}
