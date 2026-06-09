package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"todo_api/internal/config"
	"todo_api/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

// NewCreateUserHandler godoc
// @Summary      Registers a new user
// @Description  Registers a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        registerRequest  body  RegisterRequest  true  "Registration Input"
// @Success      201   {object}  models.User
// @Failure      400   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /auth/register [post]
func NewCreateUserHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var registerRequest RegisterRequest
		if err := ctx.ShouldBindBodyWithJSON(&registerRequest); err != nil {
			ctx.JSON(http.StatusBadRequest, NewErrorResponse(err.Error()))
			return
		}

		if len(registerRequest.Password) < 6 {
			ctx.JSON(http.StatusBadRequest, NewErrorResponse("password must be at least 6 characters long"))
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(registerRequest.Password), bcrypt.DefaultCost)
		if err != nil {
			err = fmt.Errorf("hashing password: %w", err)
			ctx.JSON(http.StatusInternalServerError, NewErrorResponse(err.Error()))
			return
		}

		user, err := repository.CreateNewUser(ctx.Request.Context(), pool, registerRequest.Email, string(hashedPassword))
		if err != nil {
			if errors.Is(err, repository.ErrDuplicateEmail) {
				ctx.JSON(http.StatusBadRequest, NewErrorResponse("email already registered"))
				return
			}

			ctx.JSON(http.StatusInternalServerError, NewErrorResponse(err.Error()))
			return
		}

		ctx.JSON(http.StatusCreated, user)
	}
}

// NewLoginHandler godoc
// @Summary      Authenticates a user
// @Description  Authenticates a user and returns a JWT token
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        credentials  body  LoginRequest  true  "Login credentials"
// @Success      200   {object}  LoginResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      401   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /auth/login [post]
func NewLoginHandler(pool *pgxpool.Pool, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var loginRequest LoginRequest
		if err := ctx.ShouldBindBodyWithJSON(&loginRequest); err != nil {
			ctx.JSON(http.StatusBadRequest, NewErrorResponse(err.Error()))
			return
		}

		user, err := repository.GetUserByEmail(ctx.Request.Context(), pool, loginRequest.Email)
		if err != nil {
			if errors.Is(err, repository.ErrEmailNotFound) {
				ctx.JSON(http.StatusUnauthorized, NewErrorResponse("invalid credentials"))
				return
			}
			ctx.JSON(http.StatusInternalServerError, NewErrorResponse(err.Error()))
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(loginRequest.Password))
		if err != nil {
			if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
				ctx.JSON(http.StatusUnauthorized, NewErrorResponse("invalid credentials"))
				return
			}

			ctx.JSON(http.StatusInternalServerError, NewErrorResponse(err.Error()))
			return
		}

		claims := jwt.MapClaims{
			"user_id": user.ID,
			"email":   user.Email,
			"exp":     time.Now().Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

		tokenStr, err := token.SignedString([]byte(cfg.JWTSecret))
		if err != nil {
			err = fmt.Errorf("failed to generate token: %w", err)
			ctx.JSON(http.StatusInternalServerError, NewErrorResponse(err.Error()))
			return
		}

		ctx.JSON(http.StatusOK, LoginResponse{Token: tokenStr})
	}
}
