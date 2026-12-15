package models

import "testing"

func TestWalletCanRent(t *testing.T) {
	tests := []struct {
		balance, min float64
		want         bool
	}{
		{0, 1000, false}, // T-0062: saldo $0 ya no puede arrendar
		{999, 1000, false},
		{1000, 1000, true},
		{50000, 1000, true},
		{-143, 1000, false},
		{0, 0, true}, // mínimo 0: solo bloquea con deuda (comportamiento anterior)
		{-1, 0, false},
	}
	for _, tt := range tests {
		w := &Wallet{Balance: tt.balance}
		if got := w.CanRent(tt.min); got != tt.want {
			t.Errorf("CanRent(saldo %v, mínimo %v) = %v, want %v", tt.balance, tt.min, got, tt.want)
		}
	}
}
