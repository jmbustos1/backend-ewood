package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

// ConfigHandler expone configuración pública consumida por la app mobile
// (tarifa por minuto, IVA, versión mínima soportada). Sin JWT — cacheable.
// La fuente de verdad del precio es getPricePerMinute() (ver trip.go), que
// lee PRICE_PER_MINUTE del env y cae al default si no está seteada.
// getSupportWhatsApp lee SUPPORT_WHATSAPP y lo deja solo en dígitos
// ("+56 9 1234 5678" → "56912345678"), como lo pide wa.me.
func getSupportWhatsApp() string {
	var b strings.Builder
	for _, r := range os.Getenv("SUPPORT_WHATSAPP") {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	if b.Len() < 8 {
		return ""
	}
	return b.String()
}

func ConfigHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")

	resp := map[string]interface{}{
		"pricing": map[string]interface{}{
			"price_per_minute_clp": getPricePerMinute(),
			"tax_rate":             ivaRate,
			"currency":             "CLP",
		},
		"wallet": map[string]interface{}{
			"min_balance_to_rent_clp": getMinBalanceToRent(),
		},
		"support": map[string]interface{}{
			// Número de WhatsApp para ayuda y reclamos (T-0076), solo dígitos
			// con código de país. Vacío = la app no muestra el canal.
			"whatsapp": getSupportWhatsApp(),
		},
		"app": map[string]interface{}{
			"min_supported_version": "1.0.0",
		},
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
