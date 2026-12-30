// Package auth: akun, sesi, dan otorisasi (PLAN §4.2).
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// Nilai users.role.
const (
	RoleStudent = "STUDENT"
	RoleAdmin   = "ADMIN"
)

const (
	bcryptCost   = 12
	queryTimeout = 5 * time.Second
)

// dummyHash dipakai saat email tidak ada agar waktu respons login setara.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcryptCost)

var (
	errInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi salah.")
	errAccountDisabled    = httpx.NewError(http.StatusForbidden, "ACCOUNT_DISABLED", "Akun dinonaktifkan. Hubungi admin.")
	errNotAdmin           = httpx.NewError(http.StatusForbidden, "NOT_ADMIN", "Akun ini bukan akun admin.")
	errEmailTaken         = httpx.Conflict("EMAIL_TAKEN", "Email sudah terdaftar.")
)

// Service berisi aturan akun & sesi. Dipakai handler HTTP dan CLI.
type Service struct {
	pool *pgxpool.Pool
	ttl  time.Duration
}

// NewService membuat Service; ttl adalah masa berlaku absolut sesi.
func NewService(pool *pgxpool.Pool, ttl time.Duration) *Service {
	return &Service{pool: pool, ttl: ttl}
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func passwordErrors(password string) []httpx.FieldError {
	switch {
	case len(password) < 8:
		return []httpx.FieldError{{Field: "password", Message: "minimal 8 karakter"}}
	case len(password) > 72: // batas bcrypt dalam byte
		return []httpx.FieldError{{Field: "password", Message: "maksimal 72 byte"}}
	}
	return nil
}

// identityErrors memvalidasi nama, email (sudah dinormalisasi), dan password.
func identityErrors(name, email, password string) []httpx.FieldError {
	var errs []httpx.FieldError
	if n := utf8.RuneCountInString(name); n < 2 || n > 100 {
		errs = append(errs, httpx.FieldError{Field: "name", Message: "harus 2-100 karakter"})
	}
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok || len(email) > 254 || v.Var(email, "required,email") != nil {
		errs = append(errs, httpx.FieldError{Field: "email", Message: "format email tidak valid"})
	}
	return append(errs, passwordErrors(password)...)
}

// hashPassword dipanggil sebelum context timeout query dibuat: bcrypt lambat (apalagi dengan -race).
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}

func createUser(ctx context.Context, q *sqlcdb.Queries, p sqlcdb.CreateUserParams) (sqlcdb.User, error) {
	user, err := q.CreateUser(ctx, p)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return user, errEmailTaken
	}
	return user, err
}

type clientInfo struct {
	userAgent string
	ip        string
}

// createSession membuat sesi baru dan mengembalikan token cookie (hanya hash yang disimpan).
func (s *Service) createSession(ctx context.Context, q *sqlcdb.Queries, userID uuid.UUID, ci clientInfo) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("auth: token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	p := sqlcdb.CreateSessionParams{UserID: userID, TokenHash: hashToken(token), ExpiresAt: time.Now().Add(s.ttl)}
	if ua := strings.ToValidUTF8(ci.userAgent, ""); ua != "" {
		p.UserAgent = &ua
	}
	if ip, err := netip.ParseAddr(ci.ip); err == nil {
		p.IpAddress = &ip
	}
	return token, q.CreateSession(ctx, p)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// CreateAdmin membuat akun admin (hanya dipanggil CLI).
func (s *Service) CreateAdmin(ctx context.Context, name, email, password string) error {
	name, email = strings.TrimSpace(name), normalizeEmail(email)
	if errs := identityErrors(name, email, password); len(errs) > 0 {
		return httpx.Validation(errs...)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	_, err = createUser(ctx, sqlcdb.New(s.pool), sqlcdb.CreateUserParams{Name: name, Email: email, Role: RoleAdmin, PasswordHash: hash})
	return err
}

// ResetAdminPassword mengganti password admin dan mencabut semua sesinya.
func (s *Service) ResetAdminPassword(ctx context.Context, email, password string) error {
	if errs := passwordErrors(password); len(errs) > 0 {
		return httpx.Validation(errs...)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return db.WithTx(ctx, s.pool, func(q *sqlcdb.Queries) error {
		user, err := q.GetUserByEmail(ctx, normalizeEmail(email))
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && user.Role != RoleAdmin) {
			return errors.New("akun admin tidak ditemukan")
		}
		if err != nil {
			return err
		}
		if err := q.UpdateUserPassword(ctx, sqlcdb.UpdateUserPasswordParams{ID: user.ID, PasswordHash: hash}); err != nil {
			return err
		}
		return q.DeleteSessionsByUserID(ctx, user.ID)
	})
}

// DeleteExpiredSessions menghapus sesi kedaluwarsa.
func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	return sqlcdb.New(s.pool).DeleteExpiredSessions(ctx)
}
