package middleware

import (
	"net/http"

	"github.com/anyposdev/anypos-backend/pkg/errors"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

type ErrorHandler struct {
	log *zap.Logger
}

func NewErrorHandler(log *zap.Logger) *ErrorHandler {
	return &ErrorHandler{log: log}
}

func (h *ErrorHandler) Handle(err error, c echo.Context) {
	code := http.StatusInternalServerError
	message := "internal server error"

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = he.Message.(string)
	} else {
		code = errors.HTTPStatus(err)
		if err != nil {
			message = err.Error()
		}
	}

	if code >= 500 {
		h.log.Error("server error",
			zap.Error(err),
			zap.String("path", c.Request().URL.Path),
			zap.String("method", c.Request().Method),
		)
	}

	_ = c.JSON(code, map[string]any{
		"success": false,
		"message": message,
	})
}
