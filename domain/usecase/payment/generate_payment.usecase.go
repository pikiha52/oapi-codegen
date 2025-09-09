package usecase

import (
	"context"
	"oapi-codegen/api"
)

// GeneratePayment implements PaymentUseCase.
func (p paymentUseCase) GeneratePayment(ctx context.Context, paymentRequest api.PyamentRequest) (*api.PaymentResponse, error) {
	_, span := p.Tracer.Start(ctx, "domain.usecase.payment.GeneratePayment")
	defer span.End()

	return nil, nil
}
