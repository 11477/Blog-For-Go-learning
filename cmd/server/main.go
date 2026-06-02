package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"github.com/yincharm/go-learn/internal/config"
	"github.com/yincharm/go-learn/internal/repository"
	"github.com/yincharm/go-learn/internal/router"
	"github.com/yincharm/go-learn/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := repository.ConnectDB(cfg.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := repository.RunMigrations(db); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepo(db)
	postRepo := repository.NewPostRepo(db)
	commentRepo := repository.NewCommentRepo(db)

	userService := service.NewUserService(userRepo)
	postService := service.NewPostService(postRepo)
	commentService := service.NewCommentService(commentRepo)

	store := sessions.NewCookieStore([]byte(cfg.SessionKey))

	r := gin.Default()
	router.Setup(r, userService, postService, commentService, store)

	log.Printf("Starting server on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
