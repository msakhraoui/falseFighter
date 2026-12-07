// Package baseline
package baseline

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/msakhraoui/falseFighter/internal/record"
)

type Baseline struct {
	Created time.Time                `json:"created"`
	Files   map[string]record.Record `json:"files"`
}

func New() *Baseline {
	return &Baseline{
		Created: time.Now(),
		Files:   make(map[string]record.Record),
	}
}

func (base *Baseline) Set(rec record.Record) {
	base.Files[rec.Path] = rec
}

func (base *Baseline) Save(path string) error {
	data, err := json.MarshalIndent(base, "", " ")
	if err != nil {
		return fmt.Errorf("converting to json: %w ", err)
	}
	tmp := path + ".tmp"
	err = os.WriteFile(tmp, data, 0o600)
	if err != nil {
		return fmt.Errorf("write tmp file %s %w", tmp, err)
	}
	err = os.Rename(tmp, path)
	if err != nil {
		return fmt.Errorf("rename tmp file %s %w", tmp, err)
	}
	return nil
}
