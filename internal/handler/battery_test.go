package handler

import "testing"

func TestNormalizeBattery(t *testing.T) {
	tests := []struct {
		raw, previous, want int
		anomalous           bool
	}{
		{0, 50, 0, false},
		{87, 50, 87, false},
		{100, 50, 100, false},
		{101, 50, 100, true},
		{110, 50, 100, true},
		{111, 50, 50, true},
		{255, 86, 86, true},
		{-1, 86, 86, true},
	}
	for _, tt := range tests {
		got, anomalous := normalizeBattery(tt.raw, tt.previous)
		if got != tt.want || anomalous != tt.anomalous {
			t.Errorf("normalizeBattery(%d, prev %d) = %d, %v; want %d, %v", tt.raw, tt.previous, got, anomalous, tt.want, tt.anomalous)
		}
	}
}

func TestResolveBatteryTracksAnomalies(t *testing.T) {
	const id = 9002
	t.Cleanup(func() { delete(batteryAnomalies, id) })

	if got := resolveBattery(id, 104, 99); got != 100 {
		t.Fatalf("104 → %d, want 100", got)
	}
	if v, ok := batteryAnomalies[id]; !ok || v != 104 {
		t.Fatalf("anomalía no registrada: %v %v", v, ok)
	}
	if got := resolveBattery(id, 255, 100); got != 100 {
		t.Fatalf("255 con previo 100 → %d, want 100", got)
	}
	if got := resolveBattery(id, 97, 100); got != 97 {
		t.Fatalf("97 → %d", got)
	}
	if _, ok := batteryAnomalies[id]; ok {
		t.Fatal("la anomalía debió limpiarse al volver a rango")
	}
}
