package models

import (
	"testing"
	"time"
)

func TestReuseDeadline(t *testing.T) {
	end := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	cases := map[ReuseIntent]time.Time{
		ReuseWithin1h: end.Add(time.Hour),
		ReuseTomorrow: end.Add(24 * time.Hour),
		ReuseNoPickup: end,
	}
	for intent, want := range cases {
		if got := intent.Deadline(end); !got.Equal(want) {
			t.Errorf("%s: deadline %v, want %v", intent, got, want)
		}
	}
	if ReuseIntent("otro").Valid() || ReuseIntent("").Valid() {
		t.Error("respuestas desconocidas no deben ser válidas")
	}
}

func TestClassifyTriage(t *testing.T) {
	end := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	s := func(v ReuseIntent) *string { x := string(v); return &x }
	d := func(v ReuseIntent) *time.Time { x := v.Deadline(end); return &x }
	tests := []struct {
		name     string
		intent   *string
		deadline *time.Time
		after    time.Duration // tiempo desde el fin del viaje
		want     TriageState
	}{
		{"sin respuesta", nil, nil, time.Hour, TriageNoAnswer},
		{"pueden retirarlo", s(ReuseNoPickup), d(ReuseNoPickup), time.Minute, TriagePickup},
		{"1h: a los 10 min", s(ReuseWithin1h), d(ReuseWithin1h), 10 * time.Minute, TriageOnTime},
		{"1h: a los 50 min", s(ReuseWithin1h), d(ReuseWithin1h), 50 * time.Minute, TriageDueSoon},
		{"1h: justo a la hora", s(ReuseWithin1h), d(ReuseWithin1h), time.Hour, TriageOverdue},
		{"1h: a las 3 h", s(ReuseWithin1h), d(ReuseWithin1h), 3 * time.Hour, TriageOverdue},
		{"mañana: a las 20 h", s(ReuseTomorrow), d(ReuseTomorrow), 20 * time.Hour, TriageOnTime},
		{"mañana: a las 23 h 50", s(ReuseTomorrow), d(ReuseTomorrow), 23*time.Hour + 50*time.Minute, TriageDueSoon},
		{"mañana: a las 25 h", s(ReuseTomorrow), d(ReuseTomorrow), 25 * time.Hour, TriageOverdue},
	}
	for _, tt := range tests {
		if got := ClassifyTriage(tt.intent, tt.deadline, end.Add(tt.after)); got != tt.want {
			t.Errorf("%s: %s, want %s", tt.name, got, tt.want)
		}
	}
}
