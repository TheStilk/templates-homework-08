package square

import (
	"fmt"
	"hw08/processor"
)

type SquarePaymentGateway struct{}

func (s SquarePaymentGateway) ChargeCustomer(amt float64) {
	fmt.Printf("Charging customer via Square: $%.2f\n", amt)
}

type SquarePaymentAdapter struct {
	gateway SquarePaymentGateway
}

func NewSquarePaymentAdapter() processor.IPaymentProcessor {
	return &SquarePaymentAdapter{gateway: SquarePaymentGateway{}}
}

func (a *SquarePaymentAdapter) ProcessPayment(amount float64) {
	a.gateway.ChargeCustomer(amount)
}
