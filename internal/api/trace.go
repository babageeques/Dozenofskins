package api

import (
	"context"
	"net/http"
	"time"
	"unicode/utf8"
)

// traceSlots bounds concurrent traces: each one bypasses the cache and calls the upstream sources.
var traceSlots = make(chan struct{}, 4)

// trace runs one uncached lookup and reports what every provider did and when. It powers the
// live view in the docs page and never stores its result.
func (s *Server) trace(w http.ResponseWriter, r *http.Request) {
	player := r.PathValue("player")
	if utf8.RuneCountInString(player) > 36 || !usernameRe.MatchString(player) {
		http.Error(w, "Invalid username.", http.StatusBadRequest)
		return
	}
	priority := r.URL.Query().Get("priority")
	if _, ok := s.svc.Order(priority); !ok {
		http.Error(w, priorityHelp, http.StatusBadRequest)
		return
	}
	select {
	case traceSlots <- struct{}{}:
		defer func() { <-traceSlots }()
	default:
		http.Error(w, "Too many traces running, try again shortly.", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.svc.Trace(ctx, player, priority))
}
