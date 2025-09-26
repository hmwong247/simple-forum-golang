package api

import (
	"net/http"
)

func Browse(w http.ResponseWriter, r *http.Request) {
	// db.GetDB()
	// if err != nil {
	// 	log.Error().Err(err)
	// }
	w.Write([]byte("some notes"))
}
