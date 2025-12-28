package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RecoveryMiddleware returns a gin middleware for panic recovery with logging
func RecoveryMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered interface{}) {
		logger.Error("Panic recovered",
			zap.Any("error", recovered),
			zap.String("stack", string(debug.Stack())),
			zap.String("path", c.Request.URL.Path),
			zap.String("method", c.Request.Method),
		)

		// Check if this is an API request (JSON) or web request (HTML)
		if c.GetHeader("Accept") == "application/json" || (len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api") {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
		} else {
			session := sessions.Default(c)
			c.HTML(http.StatusInternalServerError, "error.html", gin.H{
				"error":    "Внутренняя ошибка сервера: " + fmt.Sprintf("%v", recovered),
				"user_id":   session.Get("user_id"),
				"user_name": session.Get("user_name"),
				"user_role": session.Get("user_role"),
			})
		}
		c.Abort()
	})
}

