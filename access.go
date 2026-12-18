package lab

// CanViewOrder checks the simulated authenticated identity against the owner.
// In a real service the identity must come from a verified server session.
func CanViewOrder(authenticatedUser string, order Order) bool {
	return authenticatedUser != "" && authenticatedUser == order.Customer
}
