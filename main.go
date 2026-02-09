package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"unicode"
)

const version = "1.0.0"

func main() {
	outputFile := flag.String("o", "", "Output file path (default stdout)")
	showVersion := flag.Bool("version", false, "Show version information")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "json2jsonl version %s\n", version)
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <file1.json> <file2.json> ...\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "\nConverts multiple JSON files (containing objects or arrays) into a single JSONL output.")
		fmt.Fprintln(os.Stderr, "\nOptions:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nProvided by wizhut.tech company (https://wizhut.tech).")
		fmt.Fprintln(os.Stderr, "This tool is free-to-use for any purpose.")
	}
	flag.Parse()

	if *showVersion {
		fmt.Printf("json2jsonl version %s\n", version)
		os.Exit(0)
	}

	inputFiles := flag.Args()

	if len(inputFiles) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	var out io.Writer = os.Stdout
	if *outputFile != "" {
		f, err := os.Create(*outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}

	encoder := json.NewEncoder(out)

	for _, inFile := range inputFiles {
		if err := processFile(inFile, encoder); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", inFile, err)
		}
	}
}

func processFile(path string, enc *json.Encoder) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var reader io.Reader = f
	br := bufio.NewReader(reader)

	for {
		c, err := peekFirstNonSpaceChar(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		dec := json.NewDecoder(br)

		if c == '[' {
			// It's an array, flatten it
			if _, err := dec.Token(); err != nil {
				return err
			}

			for dec.More() {
				var v interface{}
				if err := dec.Decode(&v); err != nil {
					return err
				}
				if err := enc.Encode(v); err != nil {
					return err
				}
			}

			if _, err := dec.Token(); err != nil {
				return err
			}

		} else {
			// It's a single object (or value)
			var v interface{}
			if err := dec.Decode(&v); err != nil {
				return err
			}
			if err := enc.Encode(v); err != nil {
				return err
			}
		}

		// Prepare for next iteration: combine decoder's leftover buffer with original reader
		br = bufio.NewReader(io.MultiReader(dec.Buffered(), br))
	}
}

func peekFirstNonSpaceChar(br *bufio.Reader) (rune, error) {
	for {
		r, _, err := br.ReadRune()
		if err != nil {
			return 0, err
		}
		if !unicode.IsSpace(r) {
			if err := br.UnreadRune(); err != nil {
				return 0, err
			}
			return r, nil
		}
	}
}
