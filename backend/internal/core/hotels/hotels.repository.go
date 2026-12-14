package hotels

import "context"

type IRepository interface {
	Search(ctx context.Context, f SearchFilters) (SearchResultWithPagination, error)
	FindById(ctx context.Context, id string) (Hotel, error)
}
