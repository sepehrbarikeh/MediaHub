package server

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sepehr/mediahub/authentication"
	"github.com/sepehr/mediahub/config"
	"github.com/sepehr/mediahub/server/adminhandler"
	"github.com/sepehr/mediahub/server/mediahandler"
	"github.com/sepehr/mediahub/server/middleware"
	"github.com/sepehr/mediahub/server/userhandler"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	"github.com/gofiber/fiber/v2"
)

type Server struct {
	config       config.Server
	userHandler  userhandler.Handler
	mediahandler mediahandler.Handler
	adminhandler adminhandler.Handler
	Router       *fiber.App
	authService  authentication.Token
}

func New(config config.Server, userHandler userhandler.Handler, mediahandler mediahandler.Handler, adminhandler adminhandler.Handler, authService authentication.Token) Server {
	return Server{
		config:       config,
		Router:       fiber.New(),
		userHandler:  userHandler,
		mediahandler: mediahandler,
		adminhandler: adminhandler,
		authService:  authService,
	}
}

func (s Server) Serve() {

	app := s.Router

	app.Use(recover.New())
	app.Use(logger.New())

	// Serve swagger.json file directly
	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		return c.SendFile("./docs/swagger.json")
	})

	// Swagger UI
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	authMiddleware := middleware.NewAuthMiddleware(s.authService)

	s.userHandler.SetUserRoutes(app, *authMiddleware)
	s.mediahandler.SetMediaRoutes(app, *authMiddleware)
	s.adminhandler.SetAdminRoutes(app, *authMiddleware)

	log.Fatal(app.Listen(fmt.Sprintf(":%d", s.config.Port)))

}
