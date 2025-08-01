package main

import (
	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/config"
	"github.com/sepehr/mediahub/repository"
	"github.com/sepehr/mediahub/server"
	"github.com/sepehr/mediahub/server/adminhandler"
	"github.com/sepehr/mediahub/server/mediahandler"
	"github.com/sepehr/mediahub/server/userhandler"
	"github.com/sepehr/mediahub/service/adminservice"
	"github.com/sepehr/mediahub/service/mediaservice"
	"github.com/sepehr/mediahub/service/userservice"
)

func main() {

	config, err := config.Config(".")
	if err != nil {
		panic("config error")
	}

	authService := authentication.New(config.Token)

	db := repository.New(config.Db)
	db.Migrate()

	userSvc := userservice.New(db, authService)
	userHandler := userhandler.New(userSvc)

	mediaSvc := mediaservice.New(&db)
	mediaHandler := mediahandler.New(mediaSvc)

	adminSvc := adminservice.New(db)
	adminHandler := adminhandler.New(adminSvc)

	server := server.New(config.Server, userHandler, mediaHandler, adminHandler, authService)
	server.Serve()
}
