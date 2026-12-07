package main

import "net/http"

func (cfg *apiConfig) handlerResetHits(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("Forbidden action"))
		return
	}

	cfg.fileserverHits.Store(0)
	cfg.db.ResetTable(r.Context())
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hits reset to 0 and database reset to initial state"))
}
