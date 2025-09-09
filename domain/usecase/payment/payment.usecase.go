package usecase

import (
	"context"
	"oapi-codegen/api"
	tracer "oapi-codegen/pkg"
)

type paymentUseCase struct {
	Tracer tracer.Tracer
}

type PaymentUseCase interface {
	GeneratePayment(ctx context.Context, paymentRequest api.GenPaymentJSONRequestBody) (*api.PaymentResponse, error)
}

func NewPaymentUseCase(tracer tracer.Tracer) PaymentUseCase {
	return paymentUseCase{
		Tracer: tracer,
	}
}
