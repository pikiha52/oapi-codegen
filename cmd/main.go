package main

import (
	"fmt"
	"oapi-codegen/api"
	"oapi-codegen/bootstrap"
	"oapi-codegen/bootstrap/handlers"

	"github.com/gofiber/contrib/otelfiber"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	fB := fiber.New()

	app := bootstrap.NewInitializeBootstrap()

	fB.Use(logger.New())
	fB.Use(otelfiber.Middleware())

	fB.Static("/swagger", "cmd")
	fB.Group("/api/v1.0/")

	serve := handlers.NewServiceInitial(app)

	checkHandler := serve.CheckHandler()
	paymentHandler := serve.PaymentHandler(app.Tracer, app.UseCase.PaymentUseCase)

	wrapper := &handlers.ServerInterfaceWrapper{
		CheckHandler:   checkHandler,
		PaymentHandler: paymentHandler,
	}

	api.RegisterHandlers(fB, wrapper)

	appPort := fmt.Sprintf(":%s", app.Config.Server.Port)
	fB.Listen(appPort)
}
