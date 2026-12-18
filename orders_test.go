package lab

import "testing"

func TestQuote(t *testing.T) {
	cases := []struct {
		name     string
		price    int
		quantity int
		want     int
	}{
		{"one item", 2500, 1, 2250},
		{"two items", 2500, 2, 4500},
		{"three items", 4200, 3, 11340},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Quote(tc.price, tc.quantity); got != tc.want {
				t.Errorf("Quote(%d, %d) = %d; want %d", tc.price, tc.quantity, got, tc.want)
			}
		})
	}
}
