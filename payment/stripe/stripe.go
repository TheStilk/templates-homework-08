package stripe

import (
	"fmt"
	"hw08/processor"
)

type StripePaymentService struct{}

func (s StripePaymentService) MakeTransaction(totalAmount float64) {
	fmt.Printf("Making Stripe transaction of $%.2f\n", totalAmount)
}

type StripePaymentAdapter struct {
	service StripePaymentService
}

func NewStripePaymentAdapter() processor.IPaymentProcessor {
	return &StripePaymentAdapter{service: StripePaymentService{}}
}

func (a *StripePaymentAdapter) ProcessPayment(amount float64) {
	a.service.MakeTransaction(amount)
}
