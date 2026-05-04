package handler

import (
	"net/http"

	"github.com/anyposdev/anypos-backend/internal/adapters/http/request"
	"github.com/anyposdev/anypos-backend/internal/adapters/http/response"
	"github.com/anyposdev/anypos-backend/internal/application/todo"
	"github.com/anyposdev/anypos-backend/internal/domain"
	"github.com/anyposdev/anypos-backend/pkg/errors"
	"github.com/anyposdev/anypos-backend/pkg/validator"

	"github.com/labstack/echo/v4"
)

type TodoHandler struct {
	service *todo.Service
}

func NewTodoHandler(service *todo.Service) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) RegisterRoutes(e *echo.Echo) {
	g := e.Group("/api/v1/todos")
	g.POST("", h.Create)
	g.GET("", h.List)
	g.GET("/:id", h.Get)
	g.PUT("/:id", h.Update)
	g.DELETE("/:id", h.Delete)
}

func (h *TodoHandler) Create(c echo.Context) error {
	var req request.TodoCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.Fail("invalid request", nil))
	}

	if validationErrors := validator.ValidationErrors(&req); validationErrors != nil {
		return c.JSON(http.StatusBadRequest, response.Fail("validation failed", validationErrors))
	}

	todo := &domain.Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
	}

	if err := h.service.Create(c.Request().Context(), todo); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.OK(todoToResponse(todo)))
}

func (h *TodoHandler) Get(c echo.Context) error {
	id := c.Param("id")

	todo, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		if errors.HTTPStatus(err) == http.StatusNotFound {
			return c.JSON(http.StatusNotFound, response.Fail("todo not found", nil))
		}
		return err
	}

	return c.JSON(http.StatusOK, response.OK(todoToResponse(todo)))
}

func (h *TodoHandler) List(c echo.Context) error {
	todos, err := h.service.List(c.Request().Context())
	if err != nil {
		return err
	}

	resp := make([]response.TodoResponse, len(todos))
	for i, t := range todos {
		resp[i] = *todoToResponse(&t)
	}

	return c.JSON(http.StatusOK, response.OK(response.TodoListResponse{Todos: resp}))
}

func (h *TodoHandler) Update(c echo.Context) error {
	id := c.Param("id")

	var req request.TodoUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, response.Fail("invalid request", nil))
	}

	if validationErrors := validator.ValidationErrors(&req); validationErrors != nil {
		return c.JSON(http.StatusBadRequest, response.Fail("validation failed", validationErrors))
	}

	todo := &domain.Todo{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
	}

	if err := h.service.Update(c.Request().Context(), todo); err != nil {
		if errors.HTTPStatus(err) == http.StatusNotFound {
			return c.JSON(http.StatusNotFound, response.Fail("todo not found", nil))
		}
		return err
	}

	return c.JSON(http.StatusOK, response.OK(todoToResponse(todo)))
}

func (h *TodoHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		if errors.HTTPStatus(err) == http.StatusNotFound {
			return c.JSON(http.StatusNotFound, response.Fail("todo not found", nil))
		}
		return err
	}

	return c.JSON(http.StatusOK, response.OK(map[string]string{"id": id}))
}

func todoToResponse(t *domain.Todo) *response.TodoResponse {
	return &response.TodoResponse{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Completed:   t.Completed,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}
