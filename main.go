package main

import (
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

// @title MediaHub API
// @version 1.0
// @description این API برای مدیریت کاربران و فایل‌های مدیا با سیستم احراز هویت JWT است
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:4000
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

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

	userSvc := userservice.New(&db, authService)
	userHandler := userhandler.New(userSvc)

	mediaSvc := mediaservice.New(&db)
	mediaHandler := mediahandler.New(mediaSvc)

	adminSvc := adminservice.New(&db)
	adminHandler := adminhandler.New(adminSvc, acl)

	server := server.New(config.Server, userHandler, mediaHandler, adminHandler, authService)
	server.Serve()
}
