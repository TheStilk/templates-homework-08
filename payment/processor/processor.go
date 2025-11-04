package processor

type IPaymentProcessor interface {
	ProcessPayment(amount float64)
}
