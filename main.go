package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: pick [- | arg ...]")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() == 0 {
		return
	}
	// TODO: read stdin if the first argument is -
	for _, v := range flag.Args() {
		var inp string
		fmt.Fprintf(os.Stderr, "%s? ", v)
		if _, err := fmt.Scanln(&inp); err == io.EOF {
			return
		}
		switch strings.ToLower(inp) {
		case "y":
			fmt.Println(v)
		case "q":
			return
		}
	}
}
