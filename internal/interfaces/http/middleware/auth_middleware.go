// Package middleware isinya middleware Fiber yang dipake bareng-bareng di
// banyak route: cek JWT, nempelin request ID, nyatet log request, sampe
// nangkep error secara terpusat.
package middleware

import (
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/enterprise/fiber-ddd-skeleton/pkg/apperror"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/jwtutil"
	"github.com/enterprise/fiber-ddd-skeleton/pkg/response"
	"github.com/gofiber/fiber/v2"
)

const (
	LocalsUserIDKey = "auth_user_id"
	LocalsEmailKey  = "auth_email"
	LocalsRoleKey   = "auth_role"
)

// JWTAuth ngecek Bearer access token di tiap request yang masuk, terus
// nyimpen identitas user yang udah login ke Locals bawaan Fiber (biar
// bisa diakses lagi sama handler-handler setelahnya).
func JWTAuth(tokenManager *jwtutil.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return response.Fail(c, apperror.Unauthorized("missing or malformed authorization header"))
		}

		rawToken := strings.TrimPrefix(header, "Bearer ")
		claims, err := tokenManager.VerifyAccessToken(rawToken)
		if err != nil {
			return response.Fail(c, apperror.Unauthorized("invalid or expired access token"))
		}

		c.Locals(LocalsUserIDKey, claims.UserID)
		c.Locals(LocalsEmailKey, claims.Email)
		c.Locals(LocalsRoleKey, claims.Role)

		return c.Next()
	}
}

// RequireRole ngebatesin satu route cuma buat role tertentu doang (misal
// cuma "admin" yang boleh lewat). WAJIB dipasang SETELAH JWTAuth, soalnya
// dia butuh role claim yang udah ditaro sama JWTAuth duluan.
func RequireRole(allowed ...string) fiber.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		role, _ := c.Locals(LocalsRoleKey).(string)
		if _, ok := allowedSet[role]; !ok {
			return response.Fail(c, apperror.Forbidden("insufficient permissions"))
		}
		return c.Next()
	}
}

func HeaderMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		keyRequest := c.Get("key-puninar")
		timestamp := c.Get("timestamp")

		if keyRequest == "" || timestamp == "" {
			log.Println("Incomplete Parameter")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  400,
				"success": false,
				"message": "Incomplete Parameters.",
				"data":    []string{},
			})
		}

		timestampValid, err := time.Parse("2006-01-02 15:04:05", timestamp)
		if err != nil {
			log.Println("Invalid Timestamp data format")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  400,
				"success": false,
				"message": "Invalid Timestamp data format.",
				"data":    []string{},
			})
		}

		currentDate := time.Now().Format("2006-01-02")
		if timestampValid.Format("2006-01-02") < currentDate {
			log.Println("Timestamp must be greater than or equal to today's date")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  400,
				"success": false,
				"message": "Timestamp must be greater than or equal to today's date.",
				"data":    []string{},
			})
		}

		keySSOPuninar := os.Getenv("KEY_SSO_PUNINAR")
		keyHash := os.Getenv("KEY_HASH")
		appEnv := os.Getenv("APP_ENV")

		encryp := fmt.Sprintf("%s%s", keySSOPuninar, timestampValid.Format("2006-01-02 15:04:05"))

		var keyGenerate string
		if appEnv == "development" {
			keyGenerate = HashString(keyHash, encryp)

			if keyRequest != keyGenerate {
				log.Println("Invalid Credentials.")
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"status":  401,
					"success": false,
					"message": "Invalid Credentials.",
					"data":    []string{keyGenerate},
				})
			}

		} else {

			keyGenerate = HashString(keyHash, encryp)

			if keyRequest != keyGenerate {
				log.Println("Invalid Credentials.")
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"status":  401,
					"success": false,
					"message": "Invalid Credentials.",
					"data":    []string{},
				})
			}

		}

		if keyRequest != keyGenerate {
			log.Println("Invalid Credentials.")
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  401,
				"success": false,
				"message": "Invalid Credentials.",
				"data":    []string{keyGenerate},
			})
		}

		return c.Next()
	}
}

func HashString(algorithm, text string) string {
	var hash string
	switch algorithm {
	case "sha256":
		h := sha256.New()
		h.Write([]byte(text))
		hash = fmt.Sprintf("%x", h.Sum(nil))
	default:
		log.Fatalf("Unsupported hash algorithm: %s", algorithm)
	}
	return hash
}

func AuthBearer(validToken string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Missing Authorization header",
			})
		}

		// Format harus "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid Authorization header format",
			})
		}

		token := parts[1]
		if token != validToken {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid or expired token",
			})
		}

		// Token valid → lanjut ke handler berikutnya
		return c.Next()
	}
}
