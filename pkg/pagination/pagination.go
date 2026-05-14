package pagination

import (
    "math"
    "net/http"
    "strconv"

    "github.com/ekonurarifin/myapp/pkg/response"
)

// Params extract pagination params from request
func Params(r *http.Request) (int, int) {
    page, _ := strconv.Atoi(r.URL.Query().Get("page"))
    if page <= 0 {
        page = 1
    }

    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    if limit <= 0 || limit > 100 {
        limit = 10
    }

    return page, limit
}

// BuildMeta build meta response
func BuildMeta(total int64, page, limit int) *response.Meta {
    lastPage := int(math.Ceil(float64(total) / float64(limit)))
    if lastPage == 0 {
        lastPage = 1
    }

    return &response.Meta{
        Total:       total,
        CurrentPage: page,
        LastPage:    lastPage,
        Limit:       limit,
    }
}
