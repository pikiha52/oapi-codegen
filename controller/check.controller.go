package controller

import (
	"oapi-codegen/api"
	tracer "oapi-codegen/pkg"

	"github.com/gofiber/fiber/v2"
)

type checkController struct {
	Tracer tracer.Tracer
}

type ICheckController interface {
	Execute(fc *fiber.Ctx) error
}

func NewCheckController(tracer tracer.Tracer) ICheckController {
	return &checkController{
		Tracer: tracer,
	}
}

// Execute implements ICheckController.
func (c *checkController) Execute(fc *fiber.Ctx) error {
	_, span := c.Tracer.Start(fc.UserContext(), "Execute implement ICheckController")
	defer span.End()

	var apiRes api.GlobalResponses
	apiRes.ResponseCode = "200"
	apiRes.ResponseMessage = "health check"
	return fc.JSON(apiRes)
}
