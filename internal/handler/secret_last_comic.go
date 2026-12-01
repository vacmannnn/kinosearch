package handler

import "net/http"

func (h *Handler) secretLastComic(w http.ResponseWriter, r *http.Request) {
	movie, found, err := h.service.GetLastMovie(r.Context())
	if err != nil {
		h.logger.Error("failed to get last movie", "error", err)
		http.Error(w, "failed to get last movie", http.StatusInternalServerError)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}

	if err := writeMovie(w, movie); err != nil {
		h.logger.Error("failed to send last movie response", "error", err)
	}
}
