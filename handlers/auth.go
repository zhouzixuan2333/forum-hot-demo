package handlers

import (
    "net/http"
    "github.com/labstack/echo/v4"
    "golang.org/x/crypto/bcrypt"

    "forum-hot-demo/models"
    "forum-hot-demo/middleware"
)

type AuthHandler struct{}

func NewAuthHandler() *AuthHandler { return &AuthHandler{} }

type RegisterReq struct {
    Username string `json:"username"`
    Password string `json:"password"`
    Nickname string `json:"nickname"`
}

func (h *AuthHandler) Register(c echo.Context) error {
    var req RegisterReq
    if err := c.Bind(&req); err != nil || req.Username == "" || req.Password == "" {
        return echo.NewHTTPError(http.StatusBadRequest, "username and password required")
    }
    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "hash error")
    }
    user := &models.User{
        Username:     req.Username,
        PasswordHash: string(hash),
        Nickname:     req.Nickname,
    }
    if err := models.DB.Create(user).Error; err != nil {
        return echo.NewHTTPError(http.StatusConflict, "username already exists")
    }
    return c.JSON(http.StatusCreated, map[string]interface{}{
        "id":       user.ID,
        "username": user.Username,
        "nickname": user.Nickname,
    })
}

type LoginReq struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

func (h *AuthHandler) Login(c echo.Context) error {
    var req LoginReq
    if err := c.Bind(&req); err != nil || req.Username == "" || req.Password == "" {
        return echo.NewHTTPError(http.StatusBadRequest, "username and password required")
    }
    var user models.User
    if err := models.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
        return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
    }
    session, err := middleware.Store.Get(c.Request(), "session")
    if err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "session error")
    }
    session.Values[middleware.SessionUserID] = user.ID
    if err := session.Save(c.Request(), c.Response()); err != nil {
        return echo.NewHTTPError(http.StatusInternalServerError, "save session error")
    }
    return c.JSON(http.StatusOK, map[string]interface{}{
        "id":       user.ID,
        "username": user.Username,
        "nickname": user.Nickname,
    })
}

func (h *AuthHandler) Logout(c echo.Context) error {
    session, _ := middleware.Store.Get(c.Request(), "session")
    session.Values[middleware.SessionUserID] = nil
    session.Save(c.Request(), c.Response())
    return c.JSON(http.StatusOK, map[string]string{"message": "logout success"})
}