package main

import (
	"fmt"

	"github.com/msakhraoui/falseFighter/internal/baseline"
	"github.com/msakhraoui/falseFighter/internal/scanner"
)

func runInit(paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("usage: hids init <path>")
	}
	b := baseline.New()
	// (test of snapshot func, walking paths then saving set)
	for _, path := range paths {
		records, err := scanner.Walk(path)
		if err != nil {
			return fmt.Errorf("walk %s: %w", path, err)
		}
		for _, record := range records {
			b.Set(record)
		}
	}
	err := b.Save("baseline.json")
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}

	fmt.Println(len(b.Files), "Files saved !")
	return nil
}
