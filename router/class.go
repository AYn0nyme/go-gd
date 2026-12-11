package router

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/AYn0nyme/go-gd/classes"
	"github.com/AYn0nyme/go-gd/config"
)

type Router struct {
	mux *http.ServeMux
}

func (r *Router) Start(cfg config.ConfigClass) {

	r.mux = http.NewServeMux()

	// Creating a backup for an account, aka saving
	r.mux.HandleFunc("POST /database/accounts/backupGJAccountNew.php", func(w http.ResponseWriter, req *http.Request) {
		var requestData classes.NewBackupAccountRequest
		defer req.Body.Close()
		requestBody, err := io.ReadAll(req.Body)
		if err != nil {
			// Return -6
		}
		if err = json.Unmarshal(requestBody, &requestData); err != nil {
			// Return -6
		}

		// Check User Login infos
	})

	server := http.Server{
		Addr: ":" + config.Config.Port,
	}

	server.Handler = r.mux

	server.ListenAndServe()
}
