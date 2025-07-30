package main

import (

	"github.com/sepehr/mediahub/config"
	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/repository"
	"github.com/sepehr/mediahub/server"
	"github.com/sepehr/mediahub/server/handler"
	"github.com/sepehr/mediahub/service"
)


func main()  {


	config,err := config.Config(".")
	if err != nil {
		panic("config error")
	}

	authService := authentication.New(config.Token)


	db := repository.New(config.Db)
	db.Migrate()

	userSvc := service.New(db,authService)
	userHandler := handler.New(userSvc)

	server := server.New(config.Server,userHandler,authService)
	server.Serve()
}