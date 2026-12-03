package handlers

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const (
	jwtSubject       = "howfast-admin"
	minJWTSecretLen  = 32
	minAdminPassLen  = 12
	exampleJWTSecret = "change-this-to-a-long-random-string"

	defaultAdminTokenTTL = 2 * time.Hour
	maxAdminTokenTTL     = 24 * time.Hour
	adminClaimsKey       = "admin_claims"
)

// adminTokenTTL is how long a login token stays valid (ADMIN_TOKEN_TTL, e.g.
// "30m" or "4h"). It defaults to 2 hours and is capped at 24 hours.
func adminTokenTTL() time.Duration {
	d, err := time.ParseDuration(os.Getenv("ADMIN_TOKEN_TTL"))
	if err != nil || d <= 0 {
		return defaultAdminTokenTTL
	}
	if d > maxAdminTokenTTL {
		return maxAdminTokenTTL
	}
	return d
}

// revokedTokens remembers logged-out token IDs until those tokens would have
// expired anyway. It lives in memory, so a server restart forgets it; tokens are
// short-lived, which bounds that gap.
var revokedTokens = struct {
	sync.Mutex
	until map[string]time.Time
}{until: make(map[string]time.Time)}

func revokeToken(id string, exp time.Time) {
	revokedTokens.Lock()
	defer revokedTokens.Unlock()
	now := time.Now()
	for k, t := range revokedTokens.until {
		if t.Before(now) {
			delete(revokedTokens.until, k)
		}
	}
	revokedTokens.until[id] = exp
}

func isRevoked(id string) bool {
	revokedTokens.Lock()
	defer revokedTokens.Unlock()
	exp, ok := revokedTokens.until[id]
	return ok && exp.After(time.Now())
}

// AdminConfigProblem reports why the admin API is disabled, or "" when the
// ADMIN_USER / ADMIN_PASS / JWT_SECRET settings are usable.
func AdminConfigProblem() string {
	user := os.Getenv("ADMIN_USER")
	pass := os.Getenv("ADMIN_PASS")
	secret := os.Getenv("JWT_SECRET")
	switch {
	case user == "" || pass == "" || secret == "":
		return "ADMIN_USER, ADMIN_PASS and JWT_SECRET must all be set"
	case len(secret) < minJWTSecretLen:
		return "JWT_SECRET must be at least 32 characters (try: openssl rand -hex 32)"
	case secret == exampleJWTSecret:
		return "JWT_SECRET is still the .env.example value"
	case len(pass) < minAdminPassLen:
		return "ADMIN_PASS must be at least 12 characters"
	}
	return ""
}

// secureEqual compares secrets in constant time, including their lengths.
func secureEqual(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(ha[:], hb[:]) == 1
}

// AdminLogin handles POST /api/admin/login.
// It validates ADMIN_USER / ADMIN_PASS from env and returns a signed JWT.
func AdminLogin(c echo.Context) error {
	type loginBody struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var body loginBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body"})
	}

	if AdminConfigProblem() != "" {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "admin credentials not configured"})
	}
	secret := os.Getenv("JWT_SECRET")

	userOK := secureEqual(body.Username, os.Getenv("ADMIN_USER"))
	passOK := secureEqual(body.Password, os.Getenv("ADMIN_PASS"))
	if !userOK || !passOK {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
	}

	now := time.Now()
	expires := now.Add(adminTokenTTL())
	claims := jwt.RegisteredClaims{
		ID:        uuid.NewString(), // lets logout revoke this exact token
		Subject:   jwtSubject,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not sign token"})
	}

	return c.JSON(http.StatusOK, map[string]any{"token": signed, "expires_at": expires.Unix()})
}

// AdminLogout handles POST /api/admin/logout. It revokes the caller's token so
// it stops working immediately, even if it was copied somewhere.
func AdminLogout(c echo.Context) error {
	if claims, ok := c.Get(adminClaimsKey).(*jwt.RegisteredClaims); ok && claims.ID != "" {
		exp := time.Now().Add(maxAdminTokenTTL)
		if claims.ExpiresAt != nil {
			exp = claims.ExpiresAt.Time
		}
		revokeToken(claims.ID, exp)
	}
	return c.NoContent(http.StatusNoContent)
}

// AdminJWTMiddleware validates the Bearer JWT on /api/admin/* routes.
func AdminJWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if AdminConfigProblem() != "" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "admin not configured"})
		}
		secret := os.Getenv("JWT_SECRET")

		auth := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing token"})
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		// Only HS256 is accepted, the token must carry an expiry, and the
		// subject must match the one issued by AdminLogin.
		token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{},
			func(*jwt.Token) (any, error) { return []byte(secret), nil },
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithExpirationRequired(),
			jwt.WithSubject(jwtSubject),
		)
		if err != nil || !token.Valid {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}
		// Tokens must carry an ID (older ones did not) and must not be logged out.
		claims, ok := token.Claims.(*jwt.RegisteredClaims)
		if !ok || claims.ID == "" || isRevoked(claims.ID) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}
		c.Set(adminClaimsKey, claims)

		return next(c)
	}
}
