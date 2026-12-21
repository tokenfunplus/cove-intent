// Command cove-intent exports public weights or scores one prompt locally.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	intent "github.com/tokenfunplus/cove-intent"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	out := flag.String("out", "dist", "output directory for a new release")
	revision := flag.String("revision", "", "positive release number to train and export")
	path := flag.String("model", "", "model file for local scoring")
	flag.Parse()
	if *revision != "" && *path == "" && flag.NArg() == 0 {
		n, err := strconv.ParseUint(*revision, 10, 32)
		if err != nil || n == 0 {
			return errors.New("expected a positive revision")
		}
		b, manifest, err := intent.Export(uint32(n))
		if err != nil {
			return err
		}
		if err = os.MkdirAll(*out, 0755); err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(*out, "model.json"), b, 0644); err != nil {
			return err
		}
		meta, err := json.Marshal(manifest)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(*out, "manifest.json"), append(meta, '\n'), 0644); err != nil {
			return err
		}
		fmt.Printf("Revision %d, %d bytes, SHA-256 %s\n", n, len(b), manifest.SHA256)
		return nil
	}
	if *path == "" || *revision != "" || flag.NArg() != 1 {
		return errors.New("use -revision N [-out DIR] or -model FILE 'prompt'")
	}
	f, err := os.Open(*path)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, intent.MaxModelBytes+1))
	if err != nil {
		return err
	}
	model, _, err := intent.Decode(b)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(model.Scores(flag.Arg(0)))
}
