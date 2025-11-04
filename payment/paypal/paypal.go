package paypal

import "fmt"

type PayPalPaymentProcessor struct{}

func (p PayPalPaymentProcessor) ProcessPayment(amount float64) {
	fmt.Printf("Processing PayPal payment of $%.2f\n", amount)
}
