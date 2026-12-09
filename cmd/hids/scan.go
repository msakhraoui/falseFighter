package main

import (
	"fmt"

	"github.com/msakhraoui/falseFighter/internal/baseline"
	"github.com/msakhraoui/falseFighter/internal/differ"
	"github.com/msakhraoui/falseFighter/internal/scanner"
)

func runScan(paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("usage: hids scan <path>")
	}
	b, err := baseline.Load("baseline.json")
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	for _, rec := range paths {
		currRecs, err := scanner.Walk(rec)
		if err != nil {
			return fmt.Errorf("walk %w", err)
		}
		for _, currRec := range currRecs {
			baseRec := b.Get(currRec.Path)
			change := differ.Diff(baseRec, &currRec)
			if change != nil {
				fmt.Println(change.Type, change.Path)
			}
		}
	}
	return nil
}
