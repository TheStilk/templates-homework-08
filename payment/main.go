package main

import (
	"hw08/paypal"
	"hw08/processor"
	"hw08/square"
	"hw08/stripe"
)

func executePayment(p processor.IPaymentProcessor, amount float64) {
	p.ProcessPayment(amount)
}

func main() {
	var processor processor.IPaymentProcessor

	processor = paypal.PayPalPaymentProcessor{}
	executePayment(processor, 29.99)

	processor = stripe.NewStripePaymentAdapter()
	executePayment(processor, 49.99)

	processor = square.NewSquarePaymentAdapter()
	executePayment(processor, 15.75)
}
