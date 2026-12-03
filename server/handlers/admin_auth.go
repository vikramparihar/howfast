package handlers

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
)

const (
	jwtSubject       = "howfast-admin"
	minJWTSecretLen  = 32
	minAdminPassLen  = 12
	exampleJWTSecret = "change-this-to-a-long-random-string"
)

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

	claims := &jwt.StandardClaims{
		Subject:   jwtSubject,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not sign token"})
	}

	return c.JSON(http.StatusOK, map[string]string{"token": signed})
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

		token, err := jwt.ParseWithClaims(tokenStr, &jwt.StandardClaims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, echo.ErrUnauthorized
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}
		claims, ok := token.Claims.(*jwt.StandardClaims)
		if !ok || claims.Subject != jwtSubject {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token claims"})
		}

		return next(c)
	}
}
