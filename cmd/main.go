package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd new")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "new":
		fs := flag.NewFlagSet("new", flag.ExitOnError)
		tmpl := fs.String("template", "", "path to the template file (default: <root>/utils/template.txt)")
		out := fs.String("out", "", "file to overwrite (default: <root>/main.go)")
		fs.Parse(os.Args[2:])

		if *tmpl == "" || *out == "" {
			root, err := findProjectRoot()
			if err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			if *tmpl == "" {
				*tmpl = filepath.Join(root, "utils", "template.txt")
			}
			if *out == "" {
				*out = filepath.Join(root, "main.go")
			}
		}

		if err := generate(*tmpl, *out); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Println("generated", *out)

	default:
		fmt.Println("unknown command:", os.Args[1])
		os.Exit(1)
	}
}

func findProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found; run this inside your project")
		}
		dir = parent
	}
}

func generate(templatePath, outPath string) error {
	content, err := os.ReadFile(templatePath)
	if err != nil {
		return fmt.Errorf("reading template: %w", err)
	}

	header := fmt.Sprintf("// Generated at: %s\n",
		time.Now().Format("2006-01-02 15:04:05 -07:00"))

	data := append([]byte(header), content...)

	if err := os.WriteFile(outPath, data, 0644); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}