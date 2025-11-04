package main

import (
	"fmt"
	"hw08/addons"
	"hw08/beverage"
	"hw08/drinks"
)

func main() {
	var beverage1 beverage.Beverage = drinks.Espresso{}
	beverage1 = addons.NewMilk(beverage1)
	beverage1 = addons.NewSugar(beverage1)
	beverage1 = addons.NewWhippedCream(beverage1)
	fmt.Printf("%s: %.2f tg\n", beverage1.Description(), beverage1.Cost())

	var beverage2 beverage.Beverage = drinks.Tea{}
	beverage2 = addons.NewCinnamon(beverage2)
	beverage2 = addons.NewSugar(beverage2)
	fmt.Printf("%s: %.2f tg\n", beverage2.Description(), beverage2.Cost())

	var beverage3 beverage.Beverage = drinks.Latte{}
	beverage3 = addons.NewChocolateSyrup(beverage3)
	beverage3 = addons.NewWhippedCream(beverage3)
	fmt.Printf("%s: %.2f tg\n", beverage3.Description(), beverage3.Cost())

	var beverage4 beverage.Beverage = drinks.Mocha{}
	beverage4 = addons.NewMilk(beverage4)
	beverage4 = addons.NewSugar(beverage4)
	beverage4 = addons.NewCinnamon(beverage4)
	fmt.Printf("%s: %.2f tg\n", beverage4.Description(), beverage4.Cost())
}
