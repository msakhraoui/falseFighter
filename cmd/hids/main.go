package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: hids <init|scan> [paths...]")
		os.Exit(1)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "scan":
		err = runScan(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, "usage: hids <init|scan> [paths...]")
		os.Exit(1)
	}
	if err != nil {
		log.Fatal(err)
	}
}
