package main

import (
	"bufio"
	"flag"
	"fmt"
	"iter"
	"log"
	"os"
	"runtime"
	"slices"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: pick [- | arg ...]")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("pick: ")
	flag.Usage = usage
	flag.Parse()

	if err := run(flag.Args()); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return nil
	}

	f, err := openTTY()
	if err != nil {
		return err
	}
	defer f.Close()

	tty := bufio.NewScanner(f)
	stdin := bufio.NewScanner(os.Stdin)

	var items iter.Seq[string]
	if args[0] == "-" {
		items = lines(stdin)
	} else {
		items = slices.Values(args)
	}

	for item := range items {
		fmt.Fprintf(os.Stderr, "%s? ", item)
		if !tty.Scan() {
			return tty.Err()
		}
		switch tty.Text() {
		case "y", "Y":
			fmt.Println(item)
		case "q", "Q":
			return nil
		}
	}
	return stdin.Err()
}

func openTTY() (*os.File, error) {
	if runtime.GOOS == "windows" {
		return os.Open("CONIN$")
	}
	return os.Open("/dev/tty")
}

func lines(s *bufio.Scanner) iter.Seq[string] {
	return func(yield func(string) bool) {
		for s.Scan() {
			if !yield(s.Text()) {
				return
			}
		}
	}
}
