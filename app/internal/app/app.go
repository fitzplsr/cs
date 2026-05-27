package app

import (
	"io"
	"os"
	"time"
)

type Config struct {
	Root    string
	Stdout  io.Writer
	Stderr  io.Writer
	Stdin   io.Reader
	Now     func() time.Time
	Version string
}

func DefaultConfig() Config {
	wd, err := os.Getwd()
	if err != nil {
		wd = "."
	}
	return Config{
		Root:    wd,
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Stdin:   os.Stdin,
		Now:     time.Now,
		Version: "dev",
	}
}
