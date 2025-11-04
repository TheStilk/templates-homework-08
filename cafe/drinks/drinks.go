package drinks

type Espresso struct{}

func (e Espresso) Description() string {
	return "Espresso"
}

func (e Espresso) Cost() float64 {
	return 1100.0
}

type Tea struct{}

func (t Tea) Description() string {
	return "Tea"
}

func (t Tea) Cost() float64 {
	return 825.0
}

type Latte struct{}

func (l Latte) Description() string {
	return "Latte"
}

func (l Latte) Cost() float64 {
	return 1425.0
}

type Mocha struct{}

func (m Mocha) Description() string {
	return "Mocha"
}

func (m Mocha) Cost() float64 {
	return 1650.0
}
