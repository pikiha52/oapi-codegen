package bootstrap

import (
	"fmt"
	"oapi-codegen/config"
	tracer "oapi-codegen/pkg"

	"github.com/gofiber/fiber/v2/log"
)

type Application struct {
	Logger  *log.Logger
	Config  *config.Config
	Tracer  tracer.Tracer
	UseCase InitUseCase
}

func NewInitializeBootstrap() Application {
	app := Application{}

	config, err := InitConfig()
	defer func() {
		if err != nil {
			log.Error("failed init config")
		}
	}()

	app.Config = config

	initOtel, err := tracer.New(&tracer.TracerConfig{
		EndpointURL: app.Config.Otel.Uri,
		ServiceName: app.Config.Otel.ServiceName,
	})

	defer func() {
		if err != nil {
			fmt.Printf("Error shutting down tracer provider: %v", err)
			initOtel.Close()
		}
	}()

	app.Tracer = initOtel
	app.UseCase = NewInitUseCase(app)

	return app
}
