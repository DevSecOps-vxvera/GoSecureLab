package lab

// CanViewOrder is a classroom exercise using fictional identities.
// The starting rule checks login but omits ownership.
func CanViewOrder(authenticatedUser string, order Order) bool {
	return authenticatedUser != "" &&
		authenticatedUser == order.Customer
}
