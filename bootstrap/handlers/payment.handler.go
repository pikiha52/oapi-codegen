package handlers

import (
	"oapi-codegen/controller"
	usecase "oapi-codegen/domain/usecase/payment"
	tracer "oapi-codegen/pkg"
)

func (h *MyHandler) PaymentHandler(tracer tracer.Tracer, useCase usecase.PaymentUseCase) controller.IPaymentController {
	paymentController := controller.NewPaymentController(tracer, useCase)
	return paymentController
}
