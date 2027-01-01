package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/afterhours-dev-lab/svsk.skirace/internal/race"
)

const (
	fileFormat  = "svsk-skirennen"
	fileVersion = 1
)

// File is the JSON format of saved races, automatic backups and exports. The
// management page writes the same format when it exports a race.
type File struct {
	Format  string    `json:"format"`
	Version int       `json:"version"`
	SavedAt time.Time `json:"savedAt"`
	Race    race.Race `json:"race"`
}

// Decode reads and checks a race file. Errors are German and meant for the
// coordinator.
func Decode(data []byte) (File, error) {
	var f File
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if err := json.Unmarshal(data, &f); err != nil {
		var mismatch *json.UnmarshalTypeError
		if errors.As(err, &mismatch) {
			return f, fmt.Errorf("Die Datei enthält einen ungültigen Wert bei %q.", mismatch.Field)
		}
		return f, errors.New("Die Datei ist keine lesbare Sicherung. Vielleicht ist sie beschädigt oder unvollständig.")
	}
	if f.Format != fileFormat {
		return f, errors.New("Die Datei ist keine Sicherung eines Skirennens.")
	}
	if f.Version < 1 || f.Version > fileVersion {
		return f, errors.New("Die Sicherung stammt aus einer neueren Programmversion.")
	}
	return f, f.Race.Normalize()
}

// writeAtomic replaces path in one step, so a crash never leaves half a file.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
