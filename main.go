package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("hooksink", flag.ContinueOnError)
	dir := fs.String("dir", "inbox", "directory for rotated JSONL files")
	maxBytes := fs.Int64("max-bytes", 1048576, "rotate before a file grows past this size")
	addr := fs.String("addr", ":8080", "HTTP listen address")
	hookPath := fs.String("path", "/hook", "HTTP path accepting POST payloads")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *maxBytes < 128 {
		return fmt.Errorf("max-bytes must be at least 128")
	}
	if *hookPath == "" || (*hookPath)[0] != '/' {
		return fmt.Errorf("path must start with /")
	}
	fmt.Println("hooksink", *dir, *maxBytes, *addr, *hookPath)
	return nil
}
