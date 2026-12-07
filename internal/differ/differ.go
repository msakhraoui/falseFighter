// Package differ compares a trusted record with the current state of a file.
package differ

import (
	"github.com/msakhraoui/falseFighter/internal/record"
)

type ChangeType string

const (
	Created  ChangeType = "created"
	Deleted  ChangeType = "deleted"
	Modified ChangeType = "modified"
	Metadata ChangeType = "metadata"
)

type Change struct {
	Type ChangeType
	Path string
	Old  *record.Record
	New  *record.Record
}

func Diff(baseRec, currRec *record.Record) *Change {
	if baseRec == nil && currRec == nil {
		return nil
	}
	if baseRec == nil {
		return &Change{Type: Created, Path: currRec.Path, New: currRec}
	}
	if currRec == nil {
		return &Change{Type: Deleted, Path: baseRec.Path, Old: baseRec}
	}
	if baseRec.SHA256 != currRec.SHA256 {
		return &Change{Type: Modified, Path: baseRec.Path, Old: baseRec, New: currRec}
	}
	if baseRec.Mode != currRec.Mode || baseRec.UID != currRec.UID || baseRec.GID != currRec.GID {
		return &Change{Type: Metadata, Path: baseRec.Path, Old: baseRec, New: currRec}
	}
	return nil // means that no changes been done and all good
}
