package hotels

import "errors"

var ErrNotFound = errors.New("hotel not found")
var ErrInvalidSearchFilters = errors.New("invalid search filters")
