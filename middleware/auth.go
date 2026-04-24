package middleware

import (
    "net/http"

    "github.com/gorilla/sessions"
    "github.com/labstack/echo/v4"
)

var Store *sessions.CookieStore

func InitSession(secret string) {
    Store = sessions.NewCookieStore([]byte(secret))
    Store.Options = &sessions.Options{
        Path:     "/",
        MaxAge:   86400 * 7,
        HttpOnly: true,
    }
}

const SessionUserID = "user_id"

func AuthRequired(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        session, err := Store.Get(c.Request(), "session")
        if err != nil {
            return echo.NewHTTPError(http.StatusUnauthorized, "session error")
        }
        userID, ok := session.Values[SessionUserID].(int64)
        if !ok || userID == 0 {
            return echo.NewHTTPError(http.StatusUnauthorized, "please login first")
        }
        c.Set("user_id", userID)
        return next(c)
    }
}

func GetUserID(c echo.Context) int64 {
    id, _ := c.Get("user_id").(int64)
    return id
}