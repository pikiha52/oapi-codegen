package handlers

import (
	"oapi-codegen/bootstrap"
	"oapi-codegen/controller"

	"github.com/gofiber/fiber/v2"
)

type MyHandler struct {
	Application bootstrap.Application
}

func NewServiceInitial(app bootstrap.Application) MyHandler {
	return MyHandler{
		Application: app,
	}
}

type ServerInterfaceWrapper struct {
	CheckHandler   controller.ICheckController
	PaymentHandler controller.IPaymentController
}

// GenPayment implements api.ServerInterface.
func (s *ServerInterfaceWrapper) GenPayment(c *fiber.Ctx) error {
	return s.PaymentHandler.Payment(c)
}

// Check implements api.ServerInterface.
func (s *ServerInterfaceWrapper) Check(c *fiber.Ctx) error {
	return s.CheckHandler.Execute(c)
}
