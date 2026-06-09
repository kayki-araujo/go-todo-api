package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"todo_api/internal/config"
	"todo_api/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func NewAuthMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.JSON(http.StatusUnauthorized, handlers.NewErrorResponse("Authorization Header Required"))
			ctx.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" || tokenString == authHeader {
			ctx.JSON(http.StatusUnauthorized, handlers.NewErrorResponse("Invalid authorization header format"))
			ctx.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
			}

			return []byte(cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, handlers.NewErrorResponse("invalid or expired token"))
			ctx.Abort()
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			ctx.JSON(http.StatusUnauthorized, handlers.NewErrorResponse("Invalid Token claims"))
			ctx.Abort()
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			ctx.JSON(http.StatusUnauthorized, handlers.NewErrorResponse("Invalid Token claims"))
			ctx.Abort()
			return
		}

		ctx.Set("user_id", userID)
		ctx.Next()
	}
}
