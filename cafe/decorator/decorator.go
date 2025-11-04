package decorator

import "hw08/beverage"

type BeverageDecorator struct {
	beverage beverage.Beverage
}

func NewBeverageDecorator(b beverage.Beverage) *BeverageDecorator {
	return &BeverageDecorator{beverage: b}
}

func (d *BeverageDecorator) Description() string {
	return d.beverage.Description()
}

func (d *BeverageDecorator) Cost() float64 {
	return d.beverage.Cost()
}
