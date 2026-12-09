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

// Get works with baselines to pull of the single wanted record
func (base *Baseline) Get(path string) *record.Record {
	file, ok := base.Files[path]
	if !ok {
		return nil
	}
	return &file
}

// Save saves the metadata to the basefile ( json )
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

// Load the whole baseline which Get() will use it to print the wanted record
func Load(path string) (*Baseline, error) {
	jfile, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w ", path, err)
	}
	var b Baseline
	err = json.Unmarshal(jfile, &b)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &b, nil
}
