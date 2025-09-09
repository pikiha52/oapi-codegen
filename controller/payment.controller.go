package controller

import (
	"oapi-codegen/api"
	usecase "oapi-codegen/domain/usecase/payment"
	tracer "oapi-codegen/pkg"

	"github.com/gofiber/fiber/v2"
)

type paymentController struct {
	Tracer         tracer.Tracer
	PaymentUseCase usecase.PaymentUseCase
}

type IPaymentController interface {
	Payment(fc *fiber.Ctx) error
}

func NewPaymentController(tracer tracer.Tracer, useCase usecase.PaymentUseCase) IPaymentController {
	return &paymentController{
		Tracer:         tracer,
		PaymentUseCase: useCase,
	}
}

// Payment implements IPaymentController.
func (p *paymentController) Payment(fc *fiber.Ctx) error {
	newCtx, span := p.Tracer.Start(fc.UserContext(), "controller.payment.Payment")
	defer span.End()

	var apiRes api.PaymentResponse

	p.PaymentUseCase.GeneratePayment(newCtx, api.PyamentRequest{})

	apiRes.ResponseCode = "201"
	apiRes.ResponseMessage = "success"
	return fc.JSON(apiRes)
}
