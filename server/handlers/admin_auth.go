package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
)

const jwtSubject = "howfast-admin"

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

	wantUser := os.Getenv("ADMIN_USER")
	wantPass := os.Getenv("ADMIN_PASS")
	secret := os.Getenv("JWT_SECRET")

	if wantUser == "" || wantPass == "" || secret == "" {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "admin credentials not configured"})
	}

	if body.Username != wantUser || body.Password != wantPass {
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
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "admin not configured"})
		}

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
