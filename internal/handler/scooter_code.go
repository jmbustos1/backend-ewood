package handler

import (
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"ewood-backend/internal/client/postgres"
	"ewood-backend/internal/models"

	"github.com/gorilla/mux"
)

// normalizeScooterCode deja solo letras y dígitos, en mayúsculas.
func normalizeScooterCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// trailingNumber retorna el número con que termina s ("EWOOD004" → 4).
func trailingNumber(s string) (int, bool) {
	i := len(s)
	for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
		i--
	}
	if i == len(s) {
		return 0, false
	}
	n, err := strconv.Atoi(s[i:])
	return n, err == nil
}

// matchScooterCode indica si lo que escribió el usuario corresponde al código
// del scooter. Acepta el código completo ("EWOOD-004", "ewood 004") o solo su
// número ("4", "004").
func matchScooterCode(input, code string) bool {
	in, c := normalizeScooterCode(input), normalizeScooterCode(code)
	if in == "" || c == "" {
		return false
	}
	if in == c {
		return true
	}
	if _, err := strconv.Atoi(in); err != nil {
		return false // con letras solo vale la coincidencia exacta
	}
	inNum, _ := strconv.Atoi(in)
	codeNum, ok := trailingNumber(c)
	return ok && inNum == codeNum
}

// GetScooterByCodeHandler busca un scooter por el código visible en el
// vehículo, para arrendar escribiendo el código en vez de tocar el mapa.
//
//	GET /api/scooters/code/{code}
//
// Retorna el scooter aunque no esté disponible: la app decide qué mostrar
// según su status.
func GetScooterByCodeHandler(w http.ResponseWriter, r *http.Request) {
	input := mux.Vars(r)["code"]
	if len(input) > 32 || normalizeScooterCode(input) == "" {
		writeError(w, http.StatusBadRequest, "invalid_code")
		return
	}

	var scooters []models.Scooter
	if err := postgres.GDB.Where("deleted_at IS NULL").Order("id").Find(&scooters).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "database_error")
		return
	}

	if s := findScooterByCode(scooters, input); s != nil {
		writeJSON(w, http.StatusOK, s)
		return
	}
	writeError(w, http.StatusNotFound, "scooter_not_found")
}

// findScooterByCode prefiere la coincidencia exacta del código completo.
func findScooterByCode(scooters []models.Scooter, input string) *models.Scooter {
	in := normalizeScooterCode(input)
	var byNumber *models.Scooter
	for i := range scooters {
		if normalizeScooterCode(scooters[i].Code) == in {
			return &scooters[i]
		}
		if byNumber == nil && matchScooterCode(input, scooters[i].Code) {
			byNumber = &scooters[i]
		}
	}
	return byNumber
}
