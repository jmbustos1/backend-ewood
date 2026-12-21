package handler

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"ewood-backend/internal/client/postgres"
	"ewood-backend/internal/middleware"
	"ewood-backend/internal/models"

	"github.com/gorilla/mux"
)

// ── Respuesta del usuario: "¿Volverá a usar el scooter?" (T-0074) ────────────

type reuseIntentRequest struct {
	Intent string `json:"intent"`
}

// SetReuseIntentHandler guarda la respuesta del usuario al terminar su viaje.
//
//	PATCH /api/trips/{id}/reuse-intent   {"intent": "within_1h" | "tomorrow" | "no_pickup"}
//
// Solo el dueño del viaje, y solo sobre un viaje terminado. Se puede cambiar
// la respuesta. Si ese viaje sigue siendo el último del scooter, actualiza la
// hora límite que usa el triage de operaciones.
func SetReuseIntentHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	tripID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}
	var req reuseIntentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	intent := models.ReuseIntent(req.Intent)
	if !intent.Valid() {
		writeError(w, http.StatusBadRequest, "invalid_intent")
		return
	}

	var trip models.Trip
	if err := postgres.GDB.First(&trip, tripID).Error; err != nil {
		writeError(w, http.StatusNotFound, "trip not found")
		return
	}
	if trip.UserID != userID {
		writeError(w, http.StatusForbidden, "not your trip")
		return
	}
	if trip.Status != models.TripStatusCompleted || trip.EndedAt == nil {
		writeError(w, http.StatusConflict, "trip_not_completed")
		return
	}

	now := time.Now()
	tx := postgres.GDB.Begin()
	if err := tx.Model(&models.Trip{}).Where("id = ?", trip.ID).Updates(map[string]interface{}{
		"reuse_intent":    string(intent),
		"reuse_intent_at": now,
	}).Error; err != nil {
		tx.Rollback()
		writeError(w, http.StatusInternalServerError, "could_not_save_intent")
		return
	}

	// La hora límite se cuenta desde el fin del viaje guardado en el scooter.
	// Solo aplica si este viaje sigue siendo el último de ese scooter.
	var scooter models.Scooter
	var deadline *time.Time
	if err := tx.Select("id", "last_trip_id", "last_trip_ended_at").First(&scooter, trip.ScooterID).Error; err == nil &&
		scooter.LastTripID != nil && *scooter.LastTripID == trip.ID && scooter.LastTripEndedAt != nil {
		d := intent.Deadline(*scooter.LastTripEndedAt)
		deadline = &d
		if err := tx.Model(&models.Scooter{}).Where("id = ? AND last_trip_id = ?", scooter.ID, trip.ID).Updates(map[string]interface{}{
			"reuse_intent":      string(intent),
			"reuse_deadline_at": d,
		}).Error; err != nil {
			tx.Rollback()
			writeError(w, http.StatusInternalServerError, "could_not_save_intent")
			return
		}
	}
	if err := tx.Commit().Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could_not_commit")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"trip_id":           trip.ID,
		"reuse_intent":      string(intent),
		"reuse_deadline_at": deadline,
	})
}

// ── Triage de operaciones ───────────────────────────────────────────────────

// requireAdminKey valida X-Admin-Key contra ADMIN_COMMAND_KEY. Escribe la
// respuesta de error y retorna false si no corresponde.
func requireAdminKey(w http.ResponseWriter, r *http.Request) bool {
	expected := os.Getenv("ADMIN_COMMAND_KEY")
	if len(expected) < minAdminKeyLen {
		writeError(w, http.StatusServiceUnavailable, "admin_disabled")
		return false
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Admin-Key")), []byte(expected)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return false
	}
	return true
}

type triageRow struct {
	ScooterID       uint       `json:"scooter_id"`
	Code            string     `json:"code"`
	BatteryLevel    int        `json:"battery_level"`
	LastLatitude    *float64   `json:"last_latitude"`
	LastLongitude   *float64   `json:"last_longitude"`
	LastTripID      uint       `json:"last_trip_id"`
	LastTripEndedAt *time.Time `json:"last_trip_ended_at"`
	UserID          *uint      `json:"user_id"`
	UserName        *string    `json:"user_name"`
	UserEmail       *string    `json:"user_email"`
	ReuseIntent     *string    `json:"reuse_intent"`
	ReuseDeadlineAt *time.Time `json:"reuse_deadline_at"`

	// Calculados al responder
	State          models.TriageState `gorm:"-" json:"state"`
	MinutesOverdue *int               `gorm:"-" json:"minutes_overdue,omitempty"`
	MinutesLeft    *int               `gorm:"-" json:"minutes_left,omitempty"`
}

// triageStateSQL: condición SQL de cada estado. La comparación la hace la
// base sobre el índice idx_scooters_reuse_deadline; no se trae la flota.
var triageStateSQL = map[models.TriageState]string{
	models.TriagePickup:   "s.reuse_intent = 'no_pickup'",
	models.TriageOverdue:  "s.reuse_intent IN ('within_1h','tomorrow') AND s.reuse_deadline_at <= @now",
	models.TriageDueSoon:  "s.reuse_intent IN ('within_1h','tomorrow') AND s.reuse_deadline_at > @now AND s.reuse_deadline_at <= @soon",
	models.TriageOnTime:   "s.reuse_intent IN ('within_1h','tomorrow') AND s.reuse_deadline_at > @soon",
	models.TriageNoAnswer: "s.reuse_intent IS NULL",
}

// TriageHandler lista scooters detenidos según la respuesta del último viaje.
//
//	GET /api/admin/triage?state=overdue|pickup|due_soon|on_time|no_answer|action|all&limit=100&offset=0
//	X-Admin-Key: <ADMIN_COMMAND_KEY>
//
// state=action (default) = lo que requiere acción: pickup + overdue.
// Solo scooters "available" con un viaje terminado; uno en uso no aparece.
func TriageHandler(w http.ResponseWriter, r *http.Request) {
	if !requireAdminKey(w, r) {
		return
	}

	state := r.URL.Query().Get("state")
	if state == "" {
		state = "action"
	}
	var where string
	switch state {
	case "all":
		where = "TRUE"
	case "action":
		where = "(" + triageStateSQL[models.TriagePickup] + ") OR (" + triageStateSQL[models.TriageOverdue] + ")"
	default:
		cond, ok := triageStateSQL[models.TriageState(state)]
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid_state")
			return
		}
		where = cond
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	now := time.Now()
	args := map[string]interface{}{"now": now, "soon": now.Add(models.TriageDueSoonWindow)}
	const base = ` FROM scooters s LEFT JOIN users u ON u.id = s.last_trip_user_id
		WHERE s.deleted_at IS NULL AND s.status = 'available' AND s.last_trip_id IS NOT NULL`

	var rows []triageRow
	err := postgres.GDB.Raw(`SELECT s.id AS scooter_id, s.code, s.battery_level, s.last_latitude, s.last_longitude,
			s.last_trip_id, s.last_trip_ended_at, u.id AS user_id, u.name AS user_name, u.email AS user_email,
			s.reuse_intent, s.reuse_deadline_at`+base+` AND (`+where+`)
		ORDER BY s.reuse_deadline_at ASC NULLS LAST, s.last_trip_ended_at ASC
		LIMIT @limit OFFSET @offset`,
		mergeArgs(args, map[string]interface{}{"limit": limit, "offset": offset})).Scan(&rows).Error
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error")
		return
	}
	for i := range rows {
		rows[i].State = models.ClassifyTriage(rows[i].ReuseIntent, rows[i].ReuseDeadlineAt, now)
		if d := rows[i].ReuseDeadlineAt; d != nil && rows[i].State != models.TriageNoAnswer {
			mins := int(now.Sub(*d).Minutes())
			if mins >= 0 {
				rows[i].MinutesOverdue = &mins
			} else {
				left := -mins
				rows[i].MinutesLeft = &left
			}
		}
	}

	// Resumen por estado (una consulta agregada, no depende del filtro)
	type countRow struct {
		State string
		N     int
	}
	var counts []countRow
	postgres.GDB.Raw(`SELECT CASE
			WHEN `+triageStateSQL[models.TriageNoAnswer]+` THEN 'no_answer'
			WHEN `+triageStateSQL[models.TriagePickup]+` THEN 'pickup'
			WHEN `+triageStateSQL[models.TriageOverdue]+` THEN 'overdue'
			WHEN `+triageStateSQL[models.TriageDueSoon]+` THEN 'due_soon'
			ELSE 'on_time' END AS state, count(*) AS n`+base+` GROUP BY 1`, args).Scan(&counts)
	summary := map[string]int{"pickup": 0, "overdue": 0, "due_soon": 0, "on_time": 0, "no_answer": 0}
	for _, c := range counts {
		summary[c.State] = c.N
	}

	if rows == nil {
		rows = []triageRow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"generated_at": now,
		"state":        state,
		"summary":      summary,
		"count":        len(rows),
		"limit":        limit,
		"offset":       offset,
		"scooters":     rows,
	})
}

func mergeArgs(a, b map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
