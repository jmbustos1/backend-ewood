package handler

import "testing"

func TestCalculateTripCost(t *testing.T) {
	t.Setenv("PRICE_PER_MINUTE", "120")

	cases := []struct {
		name     string
		seconds  int
		minutes  int
		subtotal float64
		tax      float64
		total    float64
	}{
		{"cero segundos no cobra", 0, 0, 0, 0, 0},
		{"1 segundo cobra 1 minuto", 1, 1, 120, 23, 143},
		{"60 segundos exactos cobra 1 minuto", 60, 1, 120, 23, 143},
		{"65 segundos cobra 2 minutos", 65, 2, 240, 46, 286},
		{"10 minutos", 600, 10, 1200, 228, 1428},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := calculateTripCost(c.seconds)
			if got.MinutesCharged != c.minutes || got.Subtotal != c.subtotal || got.TaxAmount != c.tax || got.Total != c.total {
				t.Errorf("calculateTripCost(%d) = %+v; want minutes=%d subtotal=%v tax=%v total=%v",
					c.seconds, got, c.minutes, c.subtotal, c.tax, c.total)
			}
		})
	}
}

func TestGetMinBalanceToRent(t *testing.T) {
	cases := map[string]float64{"": 1000, "0": 0, "500": 500, "2500.5": 2500.5, "-1": 1000, "abc": 1000}
	for raw, want := range cases {
		t.Setenv("MIN_BALANCE_TO_RENT", raw)
		if got := getMinBalanceToRent(); got != want {
			t.Errorf("MIN_BALANCE_TO_RENT=%q → %v, want %v", raw, got, want)
		}
	}
}

func TestGetSupportWhatsApp(t *testing.T) {
	cases := map[string]string{"": "", "+56 9 6407 6222": "56964076222", "56964076222": "56964076222", "abc": "", "123": ""}
	for raw, want := range cases {
		t.Setenv("SUPPORT_WHATSAPP", raw)
		if got := getSupportWhatsApp(); got != want {
			t.Errorf("SUPPORT_WHATSAPP=%q → %q, want %q", raw, got, want)
		}
	}
}
