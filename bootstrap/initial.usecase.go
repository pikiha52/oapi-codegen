package bootstrap

import usecase "oapi-codegen/domain/usecase/payment"

type InitUseCase struct {
	PaymentUseCase usecase.PaymentUseCase
}

func NewInitUseCase(app Application) InitUseCase {
	paymentUseCase := usecase.NewPaymentUseCase(app.Tracer)
	return InitUseCase{
		PaymentUseCase: paymentUseCase,
	}
}
