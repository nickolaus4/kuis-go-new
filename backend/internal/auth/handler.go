package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/premium"
)

// CookieName adalah nama cookie sesi (samakan dengan SESSION_COOKIE di frontend).
const CookieName = "msmp_session"

const ctxUser = "auth_user"

// Handler melayani /auth/* dan menyediakan middleware sesi.
type Handler struct {
	svc      *Service
	secure   bool
	byIP     *limiter // request login+register per IP
	failures *limiter // login gagal per email
	// Serialkan login per email agar cek dan catat kegagalan tidak bisa ditembus request paralel.
	// ponytail: 64 lock bersama, cukup untuk 1 instance; pindah ke store bersama jika API diskalakan.
	loginLocks [64]sync.Mutex
}

// NewHandler membuat Handler. perMinute adalah batas login+register per IP.
func NewHandler(svc *Service, cookieSecure bool, perMinute int) *Handler {
	return &Handler{
		svc:      svc,
		secure:   cookieSecure,
		byIP:     newLimiter(perMinute, time.Minute),
		failures: newLimiter(5, 15*time.Minute),
	}
}

// Register memasang route auth pada grup /api/v1 dan mengembalikan grup khusus admin.
func (h *Handler) Register(api *gin.RouterGroup) *gin.RouterGroup {
	api.Use(h.loadSession)
	g := api.Group("/auth")
	g.POST("/register", h.limitIP, httpx.H(h.register))
	g.POST("/login", h.limitIP, httpx.H(h.login))
	g.POST("/logout", httpx.H(h.logout))
	g.GET("/me", RequireAuth, func(c *gin.Context) {
		user, _ := CurrentUser(c)
		ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
		defer cancel()
		status, err := premium.Of(ctx, sqlcdb.New(h.svc.pool), user)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		res := userResponse(user)
		res["premium"] = status
		httpx.OK(c, http.StatusOK, res)
	})
	api.PATCH("/me", RequireAuth, httpx.H(h.updateMe))
	api.PUT("/me/password", RequireAuth, httpx.H(h.changePassword))

	admin := api.Group("/admin", RequireAuth, RequireRole(RoleAdmin))
	admin.GET("/ping", func(c *gin.Context) { httpx.OK(c, http.StatusOK, gin.H{"ok": true}) })
	return admin
}

// CurrentUser mengembalikan pengguna login, jika ada.
func CurrentUser(c *gin.Context) (sqlcdb.User, bool) {
	v, _ := c.Get(ctxUser)
	user, ok := v.(sqlcdb.User)
	return user, ok
}

// RequireAuth menolak anonim (401).
func RequireAuth(c *gin.Context) {
	if _, ok := CurrentUser(c); !ok {
		httpx.Fail(c, httpx.Unauthenticated())
	}
}

// RequireRole menolak peran di luar daftar (403).
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if user, ok := CurrentUser(c); !ok || !slices.Contains(roles, user.Role) {
			httpx.Fail(c, httpx.Forbidden())
		}
	}
}

func (h *Handler) loadSession(c *gin.Context) {
	token, err := c.Cookie(CookieName)
	if err != nil || token == "" {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()
	user, err := sqlcdb.New(h.svc.pool).GetSessionUserByTokenHash(ctx, hashToken(token))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		h.setCookie(c, "", -1)
	case err != nil:
		httpx.Fail(c, err)
	case user.IsActive:
		c.Set(ctxUser, user)
		c.Set(httpx.CtxUserID, user.ID.String())
	}
}

func (h *Handler) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(CookieName, value, maxAge, "/", "", h.secure, true)
}

func (h *Handler) limitIP(c *gin.Context) {
	if wait := h.byIP.take(c.ClientIP()); wait > 0 {
		httpx.Fail(c, rateLimited(c, wait))
	}
}

func rateLimited(c *gin.Context, wait time.Duration) *httpx.AppError {
	c.Header("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
	return httpx.NewError(http.StatusTooManyRequests, httpx.CodeRateLimited, "Terlalu banyak percobaan. Coba lagi nanti.")
}
