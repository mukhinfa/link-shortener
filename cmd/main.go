package main

import (
	"log"
	"net/http"

	"github.com/muhinfa/link-shortener/configs"
	"github.com/muhinfa/link-shortener/internal/auth"
	"github.com/muhinfa/link-shortener/internal/link"
	"github.com/muhinfa/link-shortener/internal/user"
	"github.com/muhinfa/link-shortener/pkg/db"
	"github.com/muhinfa/link-shortener/pkg/jwt"
	"github.com/muhinfa/link-shortener/pkg/middleware"
)

func main() {
	config := configs.LoadConfig()
	db := db.New(&config.Db)
	router := http.NewServeMux()
	jwt := jwt.NewJWT(config.Auth.Secret)

	//Repos
	linkRepository := link.NewLinkRepository(db)
	userRepository := user.NewUserRepository(db)

	//Services
	linkService := link.NewLinkService(linkRepository)
	authService := auth.NewAuthService(userRepository, jwt)

	// Dependencies
	authDeps := auth.NewAuthHandlerDeps(config, *authService)

	// Handlers
	auth.NewAuthHandler(router, authDeps)
	link.NewLinkHandler(router,
		link.LinkHandlerDeps{
			LinkServiceInterface: linkService,
			Config:               config,
		},
	)

	// middlewarres
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)

	server := http.Server{
		Addr:    ":8081",
		Handler: stack(router),
	}

	log.Println("listen port 8081")

	server.ListenAndServe()

}
