package lab

// Order is a fictional order used only in the classroom.
type Order struct {
	ID        int
	Customer  string
	UnitPrice int // cents
}

var orders = []Order{
	{101, "Carlos", 2500},
	{102, "Ana", 4200},
	{103, "Lucia", 1800},
	{104, "Mario", 3100},
}

// Quote returns the total in cents for a quantity with a 10% discount.
// The starting implementation contains a deliberate classroom error.
func Quote(unitPrice, quantity int) int {
	subtotal := unitPrice * quantity
	return subtotal - unitPrice/10
}
