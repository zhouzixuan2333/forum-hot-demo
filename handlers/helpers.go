package handlers

import (
    "strconv"
    "github.com/labstack/echo/v4"
)

func parseID(s string) int64 {
    id, _ := strconv.ParseInt(s, 10, 64)
    return id
}

func badRequest(c echo.Context, msg string) error {
    return echo.NewHTTPError(400, msg)
}