// Package server provides the web pages and the API behind them.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
	"github.com/afterhours-dev-lab/svsk.skirace/internal/store"
)

// AppHeader lets a second start recognise an instance that already runs.
const AppHeader = "X-SVSK-Skirennen"

const maxBody = 5 << 20

// New returns the handler for the whole program.
func New(s *store.Store, files fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", http.RedirectHandler("/verwaltung", http.StatusFound))
	mux.HandleFunc("GET /verwaltung", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "verwaltung.html")
	})
	mux.HandleFunc("GET /live", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, files, "live.html")
	})
	mux.Handle("GET /static/", http.FileServerFS(files))

	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		reply(w, s.State(), nil)
	})
	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, r *http.Request) { stream(w, r, s) })
	for path, action := range map[string]func() (store.State, error){
		"start": s.RevealStart, "next": s.RevealNext, "stop": s.RevealStop,
	} {
		mux.HandleFunc("POST /api/reveal/"+path, func(w http.ResponseWriter, r *http.Request) {
			st, err := action()
			reply(w, st, err)
		})
	}
	mux.HandleFunc("PUT /api/race", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Rev  int64     `json:"rev"`
			Race race.Race `json:"race"`
		}
		if read(w, r, &in) {
			st, err := s.Update(in.Race, in.Rev)
			reply(w, st, err)
		}
	})
	mux.HandleFunc("POST /api/undo", func(w http.ResponseWriter, r *http.Request) {
		st, err := s.Undo()
		reply(w, st, err)
	})
	mux.HandleFunc("POST /api/races", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name string }
		if read(w, r, &in) {
			st, err := s.Create(in.Name)
			reply(w, st, err)
		}
	})
	mux.HandleFunc("POST /api/races/{id}/select", func(w http.ResponseWriter, r *http.Request) {
		st, err := s.Select(r.PathValue("id"))
		reply(w, st, err)
	})
	mux.HandleFunc("DELETE /api/races/{id}", func(w http.ResponseWriter, r *http.Request) {
		st, err := s.Delete(r.PathValue("id"))
		reply(w, st, err)
	})
	mux.HandleFunc("POST /api/import/preview", func(w http.ResponseWriter, r *http.Request) {
		if data, ok := body(w, r); ok {
			p, err := s.Preview(data)
			reply(w, p, err)
		}
	})
	mux.HandleFunc("POST /api/import", func(w http.ResponseWriter, r *http.Request) {
		if data, ok := body(w, r); ok {
			st, err := s.Import(data, r.URL.Query().Get("replace") == "1")
			reply(w, st, err)
		}
	})
	return localOnly(http.NewCrossOriginProtection().Handler(mux))
}

// localOnly rejects foreign host names. Together with the cross-origin check
// it keeps web pages open in the same browser away from the race data.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "localhost" && host != "127.0.0.1" {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		w.Header().Set(AppHeader, "1")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// stream sends the live state as server-sent events: once at the start and
// again after every change. Comments in between reveal dead connections.
func stream(w http.ResponseWriter, r *http.Request, s *store.Store) {
	w.Header().Set("Content-Type", "text/event-stream")
	rc := http.NewResponseController(w)
	beat := time.NewTicker(15 * time.Second)
	defer beat.Stop()
	for {
		state, changed := s.Live()
		data, err := json.Marshal(state)
		if err != nil {
			return
		}
		if _, err := fmt.Fprintf(w, "retry: 1000\ndata: %s\n\n", data); err != nil || rc.Flush() != nil {
			return
		}
		for waiting := true; waiting; {
			select {
			case <-changed:
				waiting = false
			case <-beat.C:
				if _, err := io.WriteString(w, ":\n\n"); err != nil || rc.Flush() != nil {
					return
				}
			case <-r.Context().Done():
				return
			}
		}
	}
}

func body(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		send(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "Die Datei ist zu groß."})
		return nil, false
	}
	return data, true
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	data, ok := body(w, r)
	if !ok {
		return false
	}
	if err := json.Unmarshal(data, v); err != nil {
		send(w, http.StatusBadRequest, map[string]string{"error": "Die Eingabe konnte nicht gelesen werden."})
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any, err error) {
	if err == nil {
		send(w, http.StatusOK, v)
		return
	}
	code := http.StatusUnprocessableEntity
	switch {
	case errors.Is(err, store.ErrConflict):
		code = http.StatusConflict
	case errors.Is(err, store.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, store.ErrSave):
		code = http.StatusInternalServerError
	}
	send(w, code, map[string]string{"error": err.Error()})
}

func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
