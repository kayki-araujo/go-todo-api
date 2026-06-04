package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"todo_api/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type CreateTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

type UpdateTodoInput struct {
	Title     *string `json:"title"`
	Completed *bool   `json:"completed"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

// NewCreateTodoHandler godoc
// @Summary      Create a todo
// @Description  Creates a new todo item
// @Tags         todos
// @Accept       json
// @Produce      json
// @Param        todo  body      CreateTodoInput  true  "Todo input"
// @Success      201   {object}  models.Todo
// @Failure      400   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /todo [post]
func NewCreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input CreateTodoInput

		if err := ctx.ShouldBindBodyWithJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		todo, err := repository.CreateTodo(ctx.Request.Context(), pool, input.Title, input.Completed)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		ctx.JSON(http.StatusCreated, todo)
	}
}

// NewGetAllTodosHandler godoc
// @Summary      Get all todos
// @Description  Retrieves a list of all todo items
// @Tags         todos
// @Produce      json
// @Success      200  {array}   models.Todo
// @Failure      500  {object}  ErrorResponse
// @Router       /todos [get]
func NewGetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		todos, err := repository.GetAllTodos(ctx.Request.Context(), pool)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, todos)
	}
}

// NewGetTodoHandler godoc
// @Summary      Get a todo by ID
// @Description  Retrieves a single todo item by its unique ID
// @Tags         todos
// @Produce      json
// @Param        id    path      int    true  "Todo ID"
// @Success      200   {object}  models.Todo
// @Failure      404   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /todo/{id} [get]
func NewGetTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idStr := ctx.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, ErrorResponse{Error: "Invalid todo ID"})
			return
		}

		todo, err := repository.GetTodoByID(ctx.Request.Context(), pool, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.JSON(http.StatusNotFound, ErrorResponse{Error: "Todo not found"})
				return
			}

			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, todo)
	}
}

// NewUpdateTodoHandler godoc
// @Summary      Update a todo by ID
// @Description  Updates and retrieves a todo
// @Tags         todos
// @Produce      json
// @Accept      json
// @Param        id    path      int    true  "Todo ID"
// @Param		 todo  body      UpdateTodoInput true "Todo input"
// @Success      200   {object}  models.Todo
// @Failure      400   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /todo/{id} [put]
func NewUpdateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idStr := ctx.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, ErrorResponse{Error: "Invalid todo ID"})
			return
		}

		var input UpdateTodoInput
		if err := ctx.ShouldBindBodyWithJSON(&input); err != nil {
			ctx.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		existing, err := repository.GetTodoByID(ctx.Request.Context(), pool, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				ctx.JSON(http.StatusNotFound, ErrorResponse{Error: "Todo not found"})
				return
			}

			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		title := existing.Title
		if input.Title != nil {
			title = *input.Title
		}

		completed := existing.Completed
		if input.Completed != nil {
			completed = *input.Completed
		}

		todo, err := repository.UpdateTodoById(ctx.Request.Context(), pool, id, title, completed)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, todo)
	}
}

// NewDeleteTodoHandler godoc
// @Summary      Removes a todo
// @Description  Removes a todo that matches an ID
// @Tags         todos
// @Produce      json
// @Param        id    path      int    true  "Todo ID"
// @Success      200   {object}  MessageResponse
// @Failure      422   {object}  ErrorResponse
// @Failure      404   {object}  ErrorResponse
// @Failure      500   {object}  ErrorResponse
// @Router       /todo/{id} [delete]
func NewDeleteTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		idStr := ctx.Param("id")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, ErrorResponse{Error: "Invalid todo ID"})
			return
		}

		err = repository.DeleteTodoById(ctx.Request.Context(), pool, id)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				ctx.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
				return
			}
			ctx.JSON(http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
			return
		}

		ctx.JSON(http.StatusOK, MessageResponse{Message: "todo deleted"})
	}
}
