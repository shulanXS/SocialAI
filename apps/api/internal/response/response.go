package response

import "github.com/labstack/echo/v4"

// Result is the unified API response envelope.
type Result struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message"`
}

// OK returns a successful response with data.
func OK(data interface{}) Result {
	return Result{Code: 200, Data: data, Message: "success"}
}

// Created returns 201 with data.
func Created(data interface{}) Result {
	return Result{Code: 201, Data: data, Message: "created"}
}

// BadRequest returns 400 with a message.
func BadRequest(msg string) Result {
	return Result{Code: 400, Message: msg}
}

// Unauthorized returns 401 with a message.
func Unauthorized(msg string) Result {
	return Result{Code: 401, Message: msg}
}

// Forbidden returns 403 with a message.
func Forbidden(msg string) Result {
	return Result{Code: 403, Message: msg}
}

// NotFound returns 404 with a message.
func NotFound(msg string) Result {
	return Result{Code: 404, Message: msg}
}

// Conflict returns 409 with a message.
func Conflict(msg string) Result {
	return Result{Code: 409, Message: msg}
}

// InternalError returns 500 with a message.
func InternalError(msg string) Result {
	return Result{Code: 500, Message: msg}
}

// Send sends the result as JSON.
func Send(c echo.Context, r Result) error {
	return c.JSON(r.Code, r)
}
