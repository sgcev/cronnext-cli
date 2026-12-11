package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	count := flag.Int("count", 5, "run times per expression")
	from := flag.String("from", "", "anchor time in RFC3339, defaults to now")
	layout := flag.String("format", "2006-01-02 15:04", "time layout for output")
	flag.Parse()

	if *count < 1 {
		fmt.Fprintln(os.Stderr, "--count must be at least 1")
		os.Exit(2)
	}

	anchor := time.Now().Truncate(time.Minute)
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			fmt.Fprintf(os.Stderr, "bad --from value: %v\n", err)
			os.Exit(2)
		}
		anchor = parsed
	}

	exprs := flag.Args()
	if len(exprs) == 0 {
		scanned, err := scanExpressions(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read expressions: %v\n", err)
			os.Exit(1)
		}
		exprs = scanned
	}
	if len(exprs) == 0 {
		fmt.Fprintln(os.Stderr, "no expressions given")
		os.Exit(2)
	}

	if err := run(exprs, anchor, *count, *layout, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// scanExpressions reads one expression per line, ignoring blanks and comments.
func scanExpressions(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	var out []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// run resolves each expression and writes CSV rows to w.
func run(exprs []string, anchor time.Time, count int, layout string, w io.Writer) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"expression", "index", "next_run"}); err != nil {
		return err
	}
	for _, expr := range exprs {
		sched, err := Parse(expr)
		if err != nil {
			return fmt.Errorf("%s: %w", expr, err)
		}
		for i, at := range sched.NextN(anchor, count) {
			row := []string{expr, strconv.Itoa(i + 1), at.Format(layout)}
			if err := writer.Write(row); err != nil {
				return err
			}
		}
	}
	writer.Flush()
	return writer.Error()
}
