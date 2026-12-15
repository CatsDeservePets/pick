package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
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

	// TODO: read stdin if the first argument is -
	for _, v := range args {
		fmt.Fprintf(os.Stderr, "%s? ", v)
		if !tty.Scan() {
			return tty.Err()
		}
		switch tty.Text() {
		case "y", "Y":
			fmt.Println(v)
		case "q", "Q":
			return nil
		}
	}
	return nil
}

func openTTY() (*os.File, error) {
	if runtime.GOOS == "windows" {
		return os.Open("CONIN$")
	}
	return os.Open("/dev/tty")
}
