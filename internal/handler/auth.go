package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/oziev02/EventBooker/internal/models"
	"github.com/oziev02/EventBooker/internal/service"
	"github.com/oziev02/EventBooker/pkg/logger"
	"go.uber.org/zap"
)

type AuthHandler struct {
	userService service.UserService
}

func NewAuthHandler(userService service.UserService) *AuthHandler {
	return &AuthHandler{userService: userService}
}

type LoginRequest struct {
	Email    string `json:"email" form:"email" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" form:"email" binding:"required"`
	Name     string `json:"name" form:"name" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{
			"error": "Пожалуйста, заполните все поля",
		})
		return
	}

	user, err := h.userService.Authenticate(req.Email, req.Password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Неверный email или пароль",
		})
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", user.ID.String())
	session.Set("user_email", user.Email)
	session.Set("user_name", user.Name)
	session.Set("user_role", string(user.Role))
	if err := session.Save(); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Ошибка при сохранении сессии",
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBind(&req); err != nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Пожалуйста, заполните все поля",
		})
		return
	}

	user, err := h.userService.CreateUser(req.Email, req.Name, req.Password, models.UserRoleUser)
	if err != nil {
		errorMsg := "Ошибка при регистрации"
		if err.Error() == "user already exists" || err.Error() == "email already exists" {
			errorMsg = "Пользователь с таким email уже существует"
		}
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": errorMsg,
		})
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", user.ID.String())
	session.Set("user_email", user.Email)
	session.Set("user_name", user.Name)
	session.Set("user_role", string(user.Role))
	if err := session.Save(); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Ошибка при сохранении сессии",
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusSeeOther, "/login")
}

func GetUserID(c *gin.Context) (uuid.UUID, error) {
	session := sessions.Default(c)
	userIDStr := session.Get("user_id")
	if userIDStr == nil {
		return uuid.Nil, nil
	}
	return uuid.Parse(userIDStr.(string))
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.Get()
		log.Info("RequireAuth middleware called", zap.String("path", c.Request.URL.Path))
		session := sessions.Default(c)
		userID := session.Get("user_id")
		if userID == nil {
			log.Info("User not authenticated, redirecting to login")
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		log.Info("User authenticated, continuing", zap.String("user_id", fmt.Sprintf("%v", userID)))
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		log := logger.Get()
		log.Info("RequireAdmin middleware called", zap.String("path", c.Request.URL.Path))
		session := sessions.Default(c)
		userID := session.Get("user_id")
		role := session.Get("user_role")
		
		// If user is not authenticated, RequireAuth() should have already redirected
		// But just in case, check here too
		if userID == nil {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		
		// Check if user has admin role
		roleStr := ""
		if role != nil {
			roleStr = role.(string)
		}
		
		// Log role check for debugging
		log.Info("RequireAdmin check",
			zap.String("user_id", fmt.Sprintf("%v", userID)),
			zap.String("role", roleStr),
			zap.String("expected", string(models.UserRoleAdmin)),
			zap.Bool("is_admin", roleStr == string(models.UserRoleAdmin)),
		)
		
		if roleStr != string(models.UserRoleAdmin) {
			// Check if this is an API request (JSON) or web request (HTML)
			if c.GetHeader("Accept") == "application/json" || (len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api") {
				c.JSON(http.StatusForbidden, gin.H{"error": "admin access required"})
			} else {
				errorMsg := "Доступ запрещен. Требуются права администратора."
				if roleStr == "" {
					errorMsg += " Роль не установлена."
				} else {
					errorMsg += " Ваша роль: " + roleStr
				}
				c.HTML(http.StatusForbidden, "error.html", gin.H{
					"error":    errorMsg,
					"user_id":   session.Get("user_id"),
					"user_name": session.Get("user_name"),
					"user_role": session.Get("user_role"),
				})
			}
			c.Abort()
			return
		}
		c.Next()
	}
}

