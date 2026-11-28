package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Claims berisi informasi pengguna yang tersimpan dalam JWT.
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Auth memeriksa token JWT pada request.
func Auth(jwtSecret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := strings.Fields(c.Get("Authorization"))

		if len(authHeader) != 2 ||
			!strings.EqualFold(authHeader[0], "Bearer") ||
			authHeader[1] == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Token autentikasi diperlukan atau format tidak valid.",
			})
		}

		claims := new(Claims)

		token, err := jwt.ParseWithClaims(
			authHeader[1],
			claims,
			func(token *jwt.Token) (interface{}, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, fiber.NewError(
						fiber.StatusUnauthorized,
						"Algoritma token tidak valid.",
					)
				}

				return []byte(jwtSecret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithExpirationRequired(),
		)

		if err != nil || token == nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Token tidak valid atau sudah kedaluwarsa.",
			})
		}

		if claims.UserID == 0 ||
			(claims.Role != "admin" && claims.Role != "anggota") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "Klaim token tidak valid.",
			})
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// HanyaRole membatasi akses berdasarkan role.
func HanyaRole(role string) fiber.Handler {
	return func(c fiber.Ctx) error {
		userRole, ok := c.Locals("role").(string)

		if !ok || userRole != role {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"message": "Anda tidak memiliki hak akses.",
			})
		}

		return c.Next()
	}
}

// HanyaAdmin membatasi akses khusus admin.
func HanyaAdmin() fiber.Handler {
	return HanyaRole("admin")
}

// HanyaAnggota membatasi akses khusus anggota.
func HanyaAnggota() fiber.Handler {
	return HanyaRole("anggota")
}
