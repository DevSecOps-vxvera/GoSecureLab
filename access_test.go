package lab

import "testing"

func TestCanViewOrder(t *testing.T) {
	order := Order{ID: 101, Customer: "Carlos", UnitPrice: 2500}
	cases := []struct {
		name string
		user string
		want bool
	}{
		{"owner", "Carlos", true},
		{"other customer", "Ana", false},
		{"anonymous", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanViewOrder(tc.user, order); got != tc.want {
				t.Errorf("CanViewOrder(%q, order) = %t; want %t", tc.user, got, tc.want)
			}
		})
	}
}
