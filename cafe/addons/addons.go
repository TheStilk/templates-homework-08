package addons

import (
	"hw08/beverage"
	"hw08/decorator"
)

type Milk struct {
	*decorator.BeverageDecorator
}

func NewMilk(b beverage.Beverage) beverage.Beverage {
	return &Milk{decorator.NewBeverageDecorator(b)}
}

func (m *Milk) Description() string {
	return m.BeverageDecorator.Description() + ", Milk"
}

func (m *Milk) Cost() float64 {
	return m.BeverageDecorator.Cost() + 165.0
}

type Sugar struct {
	*decorator.BeverageDecorator
}

func NewSugar(b beverage.Beverage) beverage.Beverage {
	return &Sugar{decorator.NewBeverageDecorator(b)}
}

func (s *Sugar) Description() string {
	return s.BeverageDecorator.Description() + ", Sugar"
}

func (s *Sugar) Cost() float64 {
	return s.BeverageDecorator.Cost() + 110.0
}

type WhippedCream struct {
	*decorator.BeverageDecorator
}

func NewWhippedCream(b beverage.Beverage) beverage.Beverage {
	return &WhippedCream{decorator.NewBeverageDecorator(b)}
}

func (w *WhippedCream) Description() string {
	return w.BeverageDecorator.Description() + ", Whipped Cream"
}

func (w *WhippedCream) Cost() float64 {
	return w.BeverageDecorator.Cost() + 225.0
}

type Cinnamon struct {
	*decorator.BeverageDecorator
}

func NewCinnamon(b beverage.Beverage) beverage.Beverage {
	return &Cinnamon{decorator.NewBeverageDecorator(b)}
}

func (c *Cinnamon) Description() string {
	return c.BeverageDecorator.Description() + ", Cinnamon"
}

func (c *Cinnamon) Cost() float64 {
	return c.BeverageDecorator.Cost() + 110.0
}

type ChocolateSyrup struct {
	*decorator.BeverageDecorator
}

func NewChocolateSyrup(b beverage.Beverage) beverage.Beverage {
	return &ChocolateSyrup{decorator.NewBeverageDecorator(b)}
}

func (cs *ChocolateSyrup) Description() string {
	return cs.BeverageDecorator.Description() + ", Chocolate Syrup"
}

func (cs *ChocolateSyrup) Cost() float64 {
	return cs.BeverageDecorator.Cost() + 220.0
}
