package response_test

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	"gorm.io/gorm/utils/tests"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
)

func TestNewMeta(t *testing.T) {
	meta := response.NewMeta(1, 20, 95)
	assert.NotNil(t, meta.Pagination)
	assert.Equal(t, 1, meta.Pagination.Page)
	assert.Equal(t, 20, meta.Pagination.PerPage)
	assert.Equal(t, int64(95), meta.Pagination.TotalData)
	assert.Equal(t, 5, meta.Pagination.TotalPages)

	metaZero := response.NewMeta(1, 0, 0)
	assert.Equal(t, 0, metaZero.Pagination.TotalPages)

	meta.WithSummary(map[string]any{"total_revenue": 100000})
	assert.NotNil(t, meta.Summary)
}

func TestPaginationParams_OffsetAndScopes(t *testing.T) {
	p := response.PaginationParams{Page: 3, PerPage: 15}
	assert.Equal(t, 30, p.Offset())
	assert.NotNil(t, p.Paginate())
	assert.NotNil(t, p.Scope())
	assert.NotNil(t, response.Paginate(p))
	assert.NotNil(t, response.PaginateScope(2, 10))
	assert.NotNil(t, p.Sort(response.SortColumns{"created_at": "created_at"}, "created_at", true))
}

func TestParsePagination(t *testing.T) {
	app := fiber.New()

	app.Get("/test", func(c fiber.Ctx) error {
		p := response.ParsePagination(c)
		return c.JSON(p)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/test", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	resp, err = app.Test(httptest.NewRequest("GET", "/test?page=3&limit=50&sort_by=email&sort_order=asc", nil))
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestPaginationParams_SortWhitelist(t *testing.T) {
	db, err := gorm.Open(tests.DummyDialector{}, &gorm.Config{DryRun: true})
	assert.NoError(t, err)

	allowed := response.SortColumns{"name": "name", "created": "created_at"}
	type row struct{ ID string }

	build := func(p response.PaginationParams) string {
		stmt := db.Session(&gorm.Session{DryRun: true}).Table("items").Scopes(p.Sort(allowed, "created_at", true)).Find(&[]row{}).Statement
		return stmt.SQL.String()
	}

	assert.Contains(t, build(response.PaginationParams{SortBy: "name", SortOrder: "asc"}), "ORDER BY `name`")
	assert.Contains(t, build(response.PaginationParams{SortBy: "created", SortOrder: "desc"}), "ORDER BY `created_at` DESC")

	injected := build(response.PaginationParams{SortBy: "name; DROP TABLE items", SortOrder: "asc"})
	assert.NotContains(t, injected, "DROP")
	assert.Contains(t, injected, "ORDER BY `created_at` DESC")

	assert.Contains(t, build(response.PaginationParams{}), "ORDER BY `created_at` DESC")
}
