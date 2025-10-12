// Functional Options is a design pattern in Go that allows for flexible and clean configuration of objects.
// It’s especially useful when an object has many optional configurations.
// This pattern provides several benefits:
// • Readability: It’s clear which options are being set without having to remember the order
// of parameters.
// • Extensibility: You can easily add new options without changing existing function signatures
// or calls.
// • Safety: You can ensure that the object is always in a valid state after construction. You can
// easily provide default values in the constructor. If an option isn’t provided, the default is used.
package main

import (
	"fmt"
	"io"
	"os"
)

type CliConfig struct {
	ErrStream, OutStream io.Writer
}

type Option func(*CliConfig) error

func app(words []string, cfg CliConfig) {
	for _, w := range words {
		if len(w)%2 == 0 {
			fmt.Fprintf(cfg.OutStream, "word %s is even\n", w)
		} else {
			fmt.Fprintf(cfg.ErrStream, "word %s is odd\n", w)
		}
	}
}

func WithErrStream(errStream io.Writer) Option {
	return func(c *CliConfig) error {
		c.ErrStream = errStream
		return nil
	}
}

func withOutStream(outStream io.Writer) Option {
	return func(c *CliConfig) error {
		c.OutStream = outStream
		return nil
	}
}

func NewCliConfig(opts ...Option) (CliConfig, error) {
	c := CliConfig{
		ErrStream: os.Stderr,
		OutStream: os.Stdout,
	}

	for _, opt := range opts {
		if err := opt(&c); err != nil {
			return CliConfig{}, err
		}
	}
	return c, nil
}

// call this from main
// in terminal run this command so the output and error is written in respective text files:
// go run . hi hello boltede>outstream.txt 2>errorstream.txt
func testFunctionalOptions() {
	words := os.Args[1:]
	if len(words) == 0 {
		fmt.Fprintln(os.Stderr, "No words provided.")
		os.Exit(1)
	}
	cfg, err := NewCliConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating config: %v\n", err)
		os.Exit(1)
	}
	app(words, cfg)
}
