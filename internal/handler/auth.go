package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/service"
)

type AuthHandler struct {
	userService *service.UserService
	store       *sessions.CookieStore
}

func NewAuthHandler(us *service.UserService, store *sessions.CookieStore) *AuthHandler {
	return &AuthHandler{userService: us, store: store}
}

func (h *AuthHandler) ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", templateData(c, gin.H{}))
}

func (h *AuthHandler) ShowRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", templateData(c, gin.H{}))
}

func (h *AuthHandler) Register(c *gin.Context) {
	username := c.PostForm("username")
	email := c.PostForm("email")
	password := c.PostForm("password")

	_, err := h.userService.Register(username, email, password)
	if err != nil {
		c.HTML(http.StatusBadRequest, "register.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}
	c.Redirect(http.StatusFound, "/login")
}

func (h *AuthHandler) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	user, err := h.userService.Login(username, password)
	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", templateData(c, gin.H{"Error": err.Error()}))
		return
	}

	session, _ := h.store.Get(c.Request, "blog-session")
	session.Values["user_id"] = user.ID
	session.Save(c.Request, c.Writer)

	c.Redirect(http.StatusFound, "/")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	session, _ := h.store.Get(c.Request, "blog-session")
	session.Values["user_id"] = nil
	session.Save(c.Request, c.Writer)

	if c.GetHeader("Content-Type") == "application/json" {
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
	} else {
		c.Redirect(http.StatusFound, "/")
	}
}
