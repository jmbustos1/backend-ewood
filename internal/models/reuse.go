package models

import "time"

// ReuseIntent es la respuesta del usuario a "¿Volverá a usar el scooter?" al
// terminar un viaje (T-0074).
type ReuseIntent string

const (
	ReuseWithin1h ReuseIntent = "within_1h" // "Sí, dentro de 1 hora como máximo"
	ReuseTomorrow ReuseIntent = "tomorrow"  // "Sí, lo devolveré mañana"
	ReuseNoPickup ReuseIntent = "no_pickup" // "No, pueden retirarlo"
)

// Valid indica si es una de las respuestas aceptadas.
func (r ReuseIntent) Valid() bool {
	return r == ReuseWithin1h || r == ReuseTomorrow || r == ReuseNoPickup
}

// Deadline retorna hasta cuándo puede quedar el scooter donde está, contado
// desde el fin del viaje: 1 hora, 24 horas ("mañana") o de inmediato.
func (r ReuseIntent) Deadline(tripEndedAt time.Time) time.Time {
	switch r {
	case ReuseWithin1h:
		return tripEndedAt.Add(time.Hour)
	case ReuseTomorrow:
		return tripEndedAt.Add(24 * time.Hour)
	default:
		return tripEndedAt
	}
}

// TriageState clasifica un scooter para operaciones según la respuesta del
// último viaje y la hora límite.
type TriageState string

const (
	TriagePickup   TriageState = "pickup"    // el usuario dijo que pueden retirarlo
	TriageOverdue  TriageState = "overdue"   // dijo que volvería y el plazo venció
	TriageDueSoon  TriageState = "due_soon"  // vence dentro de TriageDueSoonWindow
	TriageOnTime   TriageState = "on_time"   // dentro del plazo
	TriageNoAnswer TriageState = "no_answer" // no respondió la pregunta
)

// TriageDueSoonWindow es cuánto antes del plazo un scooter pasa a "por vencer".
const TriageDueSoonWindow = 15 * time.Minute

// ClassifyTriage calcula el estado de triage en el instante now.
func ClassifyTriage(intent *string, deadline *time.Time, now time.Time) TriageState {
	if intent == nil || deadline == nil || !ReuseIntent(*intent).Valid() {
		return TriageNoAnswer
	}
	if ReuseIntent(*intent) == ReuseNoPickup {
		return TriagePickup
	}
	switch {
	case !now.Before(*deadline):
		return TriageOverdue
	case deadline.Sub(now) <= TriageDueSoonWindow:
		return TriageDueSoon
	default:
		return TriageOnTime
	}
}
