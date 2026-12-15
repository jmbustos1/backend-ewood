package handler

import (
	"net/http/httptest"
	"strings"
	"testing"

	"ewood-backend/internal/models"
)

func TestMatchScooterCode(t *testing.T) {
	tests := []struct {
		input, code string
		want        bool
	}{
		{"4", "EWOOD-004", true},
		{"004", "EWOOD-004", true},
		{"0004", "EWOOD-004", true},
		{"EWOOD-004", "EWOOD-004", true},
		{"ewood 004", "EWOOD-004", true},
		{"ewood004", "EWOOD-004", true},
		{"5", "EWOOD-004", false},
		{"40", "EWOOD-004", false},
		{"EWOOD-4", "EWOOD-004", false}, // con letras, solo exacto
		{"", "EWOOD-004", false},
		{"--", "EWOOD-004", false},
		{"TEST", "EWOOD-TEST", false},
		{"EWOOD-TEST", "EWOOD-TEST", true},
		{"0", "EWOOD-TEST", false},
	}
	for _, tt := range tests {
		if got := matchScooterCode(tt.input, tt.code); got != tt.want {
			t.Errorf("matchScooterCode(%q, %q) = %v, want %v", tt.input, tt.code, got, tt.want)
		}
	}
}

func TestFindScooterByCode(t *testing.T) {
	fleet := []models.Scooter{{ID: 1, Code: "EWOOD-001"}, {ID: 2, Code: "EWOOD-TEST"}, {ID: 4, Code: "EWOOD-004"}, {ID: 9, Code: "4"}}
	if s := findScooterByCode(fleet, "1"); s == nil || s.ID != 1 {
		t.Errorf("\"1\" → %v, want scooter 1", s)
	}
	if s := findScooterByCode(fleet, "4"); s == nil || s.ID != 9 {
		t.Errorf("\"4\" debe preferir el código exacto \"4\" (scooter 9), got %v", s)
	}
	if s := findScooterByCode(fleet, "004"); s == nil || s.ID != 4 {
		t.Errorf("\"004\" → %v, want scooter 4", s)
	}
	if s := findScooterByCode(fleet, "77"); s != nil {
		t.Errorf("\"77\" → %v, want nil", s)
	}
}

func TestValidateStartCode(t *testing.T) {
	tests := []struct {
		typed    string
		wantOK   bool
		wantBody string
	}{
		{"5", true, ""},
		{"005", true, ""},
		{"EWOOD-005", true, ""},
		{"", false, "scooter_code_required"},
		{"   ", false, "scooter_code_required"},
		{"4", false, "invalid_scooter_code"},
		{"hola", false, "invalid_scooter_code"},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		ok := validateStartCode(w, tt.typed, "EWOOD-005")
		if ok != tt.wantOK || (!ok && (w.Code != 400 || !strings.Contains(w.Body.String(), tt.wantBody))) {
			t.Errorf("validateStartCode(%q) = %v, %d %s", tt.typed, ok, w.Code, w.Body.String())
		}
	}
}
