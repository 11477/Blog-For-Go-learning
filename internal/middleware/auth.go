package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/service"
)

func AuthRequired(store *sessions.CookieStore, userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := store.Get(c.Request, "blog-session")
		userID, ok := session.Values["user_id"].(int)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		user, err := userService.FindByID(userID)
		if err != nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Set("user_id", userID)
		c.Next()
	}
}

func SetUser(store *sessions.CookieStore, userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := store.Get(c.Request, "blog-session")
		if userID, ok := session.Values["user_id"].(int); ok {
			if user, err := userService.FindByID(userID); err == nil {
				c.Set("user", user)
				c.Set("user_id", userID)
			}
		}
		c.Next()
	}
}
