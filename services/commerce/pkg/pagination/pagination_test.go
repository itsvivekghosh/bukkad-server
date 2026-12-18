package pagination

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestCursorEncoder(t *testing.T) {
	e := &CursorEncoder{}
	require.Equal(t, "abc", e.Encode("abc"))
	require.Equal(t, "42", e.Encode(int64(42)))
	require.Equal(t, "7", e.Encode(7))
	require.Equal(t, "", e.Encode(1.5))
	require.Equal(t, int64(42), mustDecode(t, e, "42"))
	_, err := e.Decode("abc")
	require.Error(t, err)
	_, err = e.Decode("")
	require.Error(t, err)
}

func mustDecode(t *testing.T, e *CursorEncoder, s string) int64 {
	t.Helper()
	v, err := e.Decode(s)
	require.NoError(t, err)
	return v
}

func TestSplitAndTrimAndJoin(t *testing.T) {
	require.Nil(t, splitAndTrim("", ","))
	require.Equal(t, []string{"a", "b", "c"}, splitAndTrim("a,b,c", ","))
	require.Equal(t, []string{"a", "b"}, splitAndTrim(" a , b ", ","))
	require.Equal(t, []string{"a"}, splitAndTrim("a", ","))
	require.Equal(t, []string{"a", "b"}, split("a,b", ","))
	require.Equal(t, []string{"a", "b", "c"}, split("a,b,c", ","))
	require.Equal(t, []string{"abc"}, split("abc", ","))
	require.Equal(t, "", trim("   \t\n\r"))
	require.Equal(t, "x", trim(" \t x \r\n"))
	require.Equal(t, "", join(nil, ","))
	require.Equal(t, "a", join([]string{"a"}, ","))
	require.Equal(t, "a, b, c", join([]string{"a", "b", "c"}, ", "))
}

func TestParsePageRequest(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		req := ParsePageRequest(c)
		require.Equal(t, 1, req.Page)
		require.Equal(t, 20, req.Size)
		require.Equal(t, 0, req.Offset())
		require.Equal(t, 20, req.Limit())
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/", nil))
	require.NoError(t, err)
}

func httptestNewRequest(method, path string, body interface{}) *http.Request {
	req, err := http.NewRequest(method, path, nil)
	if err != nil {
		panic(err)
	}
	return req
}

func TestParsePageRequestValues(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		req := ParsePageRequest(c)
		require.Equal(t, 3, req.Page)
		require.Equal(t, 50, req.Size)
		require.Equal(t, 100, req.Offset())
		require.Equal(t, 50, req.Limit())
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/?page=3&size=50", nil))
	require.NoError(t, err)
}

func TestParsePageRequestClamps(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		req := ParsePageRequest(c)
		require.Equal(t, 100, req.Size)
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/?size=500", nil))
	require.NoError(t, err)
}

func TestParseCursorRequest(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		req := ParseCursorRequest(c)
		require.Equal(t, 20, req.Limit)
		require.Equal(t, "", req.Cursor)
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/", nil))
	require.NoError(t, err)

	app2 := fiber.New()
	app2.Get("/", func(c *fiber.Ctx) error {
		req := ParseCursorRequest(c)
		require.Equal(t, "abc", req.Cursor)
		require.Equal(t, 100, req.Limit)
		return c.SendString("ok")
	})
	_, err = app2.Test(httptestNewRequest("GET", "/?cursor=abc&limit=500", nil))
	require.NoError(t, err)
}

func TestDefaultRequests(t *testing.T) {
	require.Equal(t, PageRequest{Page: 1, Size: 20}, DefaultPageRequest())
	require.Equal(t, CursorRequest{Limit: 20}, DefaultCursorRequest())
}

func TestParseSort(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		require.Nil(t, ParseSort(c, []string{"a"}))
		require.Equal(t, []SortField{
			{Field: "created_at", Direction: SortDesc},
			{Field: "name", Direction: SortAsc},
			{Field: "price", Direction: SortDesc},
		}, ParseSort(c, []string{"created_at", "name", "price"}))
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/?sort=created_at:desc,name,price:desc,bad", nil))
	require.NoError(t, err)
}

func TestParseSortWhitespace(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		require.Equal(t, []SortField{{Field: "a", Direction: SortAsc}}, ParseSort(c, []string{"a"}))
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/?sort=%20a%20:%20asc%20,,b", nil))
	require.NoError(t, err)
}

func TestSortClause(t *testing.T) {
	require.Empty(t, SortClause(nil))
	require.Empty(t, SortClause([]SortField{}))
	require.Equal(t, "ORDER BY a asc, b desc", SortClause([]SortField{{Field: "a", Direction: SortAsc}, {Field: "b", Direction: SortDesc}}))
}

func TestParsePaginationParams(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error {
		p := ParsePaginationParams(c, []string{"name"})
		require.Equal(t, 1, p.Page)
		require.Equal(t, 20, p.Size)
		require.Equal(t, []SortField{{Field: "name", Direction: SortAsc}}, p.Sort)
		require.Equal(t, "q", p.Filter.Search)
		require.Equal(t, "OPEN", p.Filter.Status)
		require.Equal(t, "2026-01-01T00:00:00Z", p.Filter.From)
		require.Equal(t, "2026-01-02T00:00:00Z", p.Filter.To)
		return c.SendString("ok")
	})
	_, err := app.Test(httptestNewRequest("GET", "/?sort=name&search=q&status=OPEN&from=2026-01-01T00:00:00Z&to=2026-01-02T00:00:00Z", nil))
	require.NoError(t, err)
}

func TestPaginator(t *testing.T) {
	p := NewPaginator(0, 0)
	require.Equal(t, 1, p.Page)
	require.Equal(t, DefaultPageSize, p.PageSize)
	require.Equal(t, 0, p.Offset)
	require.Equal(t, "created_at", p.SortBy)
	require.Equal(t, "desc", p.SortOrder)
	require.False(t, p.HasNext())
	require.False(t, p.HasPrev())

	p2 := NewPaginator(-3, 500)
	require.Equal(t, 1, p2.Page)
	require.Equal(t, MaxPageSize, p2.PageSize)
	require.Equal(t, 0, p2.Offset)

	p3 := NewPaginator(3, 10).WithTotal(25).WithSort("name", "asc")
	require.Equal(t, int64(25), p3.TotalItems)
	require.Equal(t, 3, p3.TotalPages)
	require.Equal(t, "name", p3.SortBy)
	require.Equal(t, "asc", p3.SortOrder)
	require.False(t, p3.HasNext()) // Page 3 of 3 has no next
	require.True(t, p3.HasPrev())

	p4 := NewPaginator(1, 10).WithTotal(0)
	require.Equal(t, 0, p4.TotalPages)
	require.False(t, p4.HasNext())
	require.False(t, p4.HasPrev())
}

func TestPaginatorValidationHelpers(t *testing.T) {
	require.True(t, IsValidSortOrder("asc"))
	require.True(t, IsValidSortOrder("desc"))
	require.False(t, IsValidSortOrder("ASC"))
	require.Equal(t, "asc", ValidateSortOrder("asc"))
	require.Equal(t, "desc", ValidateSortOrder("desc"))
	require.Equal(t, "desc", ValidateSortOrder("sideways"))
	require.Equal(t, 20, DefaultPageSize)
	require.Equal(t, 100, MaxPageSize)
}

func TestNewPageResponse(t *testing.T) {
	r := NewPageResponse(1, 10, 25)
	require.Equal(t, 1, r.Page)
	require.Equal(t, 10, r.Size)
	require.Equal(t, int64(25), r.Total)
	require.Equal(t, 3, r.TotalPages)
	require.True(t, r.HasMore)

	r2 := NewPageResponse(3, 10, 25)
	require.False(t, r2.HasMore)

	r3 := NewPageResponse(1, 0, 100)
	require.Equal(t, 0, r3.TotalPages)
	require.False(t, r3.HasMore)

	r4 := NewCursorResponse("next", true, 20)
	require.Equal(t, "next", r4.NextCursor)
	require.True(t, r4.HasMore)
	require.Equal(t, 20, r4.Size)
}