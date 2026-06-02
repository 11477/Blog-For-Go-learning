package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/handler"
	"github.com/yincharm/go-learn/internal/middleware"
	"github.com/yincharm/go-learn/internal/service"
)

func Setup(
	r *gin.Engine,
	us *service.UserService,
	ps *service.PostService,
	cs *service.CommentService,
	store *sessions.CookieStore,
) {
	authHandler := handler.NewAuthHandler(us, store)
	postHandler := handler.NewPostHandler(ps, cs)
	commentHandler := handler.NewCommentHandler(cs, ps)

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")
	r.Use(middleware.SetUser(store, us))

	// 页面路由
	r.GET("/", postHandler.Index)
	r.GET("/posts/new", middleware.AuthRequired(store, us), postHandler.New)
	r.GET("/posts/:id", postHandler.Show)
	r.GET("/posts/:id/edit", middleware.AuthRequired(store, us), postHandler.Edit)
	r.GET("/login", authHandler.ShowLogin)
	r.GET("/register", authHandler.ShowRegister)

	// 表单提交路由
	r.POST("/api/register", authHandler.Register)
	r.POST("/api/login", authHandler.Login)
	r.POST("/api/posts/:id", middleware.AuthRequired(store, us), postHandler.Update)
	r.POST("/api/posts/:id/delete", middleware.AuthRequired(store, us), postHandler.Delete)
	r.POST("/api/comments/:id/delete", middleware.AuthRequired(store, us), commentHandler.Delete)

	// JSON API 路由
	api := r.Group("/api")
	{
		api.GET("/posts", postHandler.APIList)
		api.GET("/posts/:id", postHandler.APIShow)
		api.POST("/posts", middleware.AuthRequired(store, us), postHandler.APICreate)
		api.PUT("/posts/:id", middleware.AuthRequired(store, us), postHandler.APIUpdate)
		api.DELETE("/posts/:id", middleware.AuthRequired(store, us), postHandler.APIDelete)
		api.POST("/posts/:id/comments", middleware.AuthRequired(store, us), commentHandler.APICreate)
		api.DELETE("/comments/:id", middleware.AuthRequired(store, us), commentHandler.APIDelete)
		api.POST("/logout", middleware.AuthRequired(store, us), authHandler.Logout)
	}
}
