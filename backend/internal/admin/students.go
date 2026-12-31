package admin

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type student struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	GradeLevel    *int16     `json:"grade_level"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	AttemptsCount int64      `json:"attempts_count"`
}

func (h *Handler) list(c *gin.Context) error {
	var details []httpx.FieldError
	number := func(field string, def, low, high int) int {
		n, err := strconv.Atoi(c.DefaultQuery(field, strconv.Itoa(def)))
		if err != nil || n < low || n > high {
			details = append(details, httpx.FieldError{Field: field, Message: "nilai tidak valid"})
			return def
		}
		return n
	}
	page, size := number("page", 1, 1, math.MaxInt32/100), number("page_size", 20, 1, 100)
	var p sqlcdb.ListStudentsParams
	if s := strings.TrimSpace(strings.ReplaceAll(c.Query("q"), "\x00", "")); s != "" {
		s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
		p.Search = &s
	}
	if c.Query("grade") != "" {
		g := int16(number("grade", 7, 7, 9)) //nolint:gosec // dibatasi 7..9
		p.Grade = &g
	}
	switch status := c.Query("status"); status {
	case "":
	case "active", "inactive":
		active := status == "active"
		p.Active = &active
	default:
		details = append(details, httpx.FieldError{Field: "status", Message: "nilai tidak valid"})
	}
	if details != nil {
		return httpx.Validation(details...)
	}
	p.RowLimit, p.RowOffset = int32(size), int32((page-1)*size) //nolint:gosec // dibatasi di atas
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListStudents(ctx, p)
	if err != nil {
		return err
	}
	var total int64
	if len(rows) > 0 {
		total = rows[0].Total
	} else if page > 1 {
		p.RowLimit, p.RowOffset = 1, 0
		first, err := q.ListStudents(ctx, p)
		if err != nil {
			return err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]student, len(rows))
	for i, r := range rows {
		items[i] = student{r.ID, r.Name, r.Email, r.GradeLevel, r.IsActive, r.CreatedAt.UTC(), r.LastLoginAt, r.AttemptsCount}
	}
	httpx.Page(c, items, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}
