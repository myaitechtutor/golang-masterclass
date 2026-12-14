package pricing

const TaxRate = 18

type Order struct {
	Price int
	qty   int
}

func Total(price, qty int) int { return price * qty }
func Final(n int) int          { return n - discount(n) }
