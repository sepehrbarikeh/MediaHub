package main

import (
	"context"
	"fmt"

	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/config"
	"github.com/sepehr/mediahub/pkg/seeder"
	"github.com/sepehr/mediahub/repository"
	"github.com/sepehr/mediahub/server"
	"github.com/sepehr/mediahub/server/adminhandler"
	"github.com/sepehr/mediahub/server/mediahandler"
	"github.com/sepehr/mediahub/server/middleware"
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

	

	db := repository.New(config.Db)
	db.Migrate()
	seeder.SeedRolesAndPermissions(db.DB)

	authService := authentication.New(config.Token)

	acl := middleware.New(db)

	userSvc := userservice.New(db, authService)
	userHandler := userhandler.New(userSvc)

	mediaSvc := mediaservice.New(&db)
	mediaHandler := mediahandler.New(mediaSvc)

	adminSvc := adminservice.New(db)
	adminHandler := adminhandler.New(adminSvc,acl)

	err = adminSvc.DeleteMedia(context.Background(),"5")
	
	fmt.Println(err)


	server := server.New(config.Server, userHandler, mediaHandler, adminHandler, authService)
	server.Serve()
}
