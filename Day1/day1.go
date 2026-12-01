package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type frequency struct {
	id    int64
	count int
}

func (f frequency) ranksAheadOf(other frequency, leastCommon bool) bool {
	if f.count == other.count {
		return f.id < other.id
	}
	if leastCommon {
		return f.count < other.count
	}
	return f.count > other.count
}

type ranking [3]frequency

func (r *ranking) add(candidate frequency, leastCommon bool) {
	for i, current := range r {
		if current.count == 0 {
			r[i] = candidate
			break
		}
		if candidate.ranksAheadOf(current, leastCommon) {
			r[i], candidate = candidate, current
		}
	}
}

func (r ranking) product() int64 {
	return r[0].id * r[1].id * r[2].id
}

func solve(input io.Reader) (partOne, partTwo int64, err error) {
	counts := make(map[int64]int)
	scanner := bufio.NewScanner(input)
	for line := 1; scanner.Scan(); line++ {
		value := strings.TrimSpace(scanner.Text())
		if value == "" {
			continue
		}
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("line %d: %w", line, err)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, err
	}
	if len(counts) < 3 {
		return 0, 0, fmt.Errorf("need at least three distinct IDs")
	}

	var mostCommon, leastCommon ranking
	for id, count := range counts {
		candidate := frequency{id: id, count: count}
		mostCommon.add(candidate, false)
		leastCommon.add(candidate, true)
	}

	return mostCommon.product(), leastCommon.product(), nil
}

func run(part int, args []string) error {
	if part < 0 || part > 2 {
		return fmt.Errorf("part must be 0 (both), 1, or 2")
	}

	var input io.Reader = os.Stdin
	switch len(args) {
	case 0:
	case 1:
		file, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer file.Close()
		input = file
	default:
		return fmt.Errorf("usage: day1 [-part 0|1|2] [input-file]")
	}

	partOne, partTwo, err := solve(input)
	if err != nil {
		return err
	}
	switch part {
	case 1:
		_, err = fmt.Fprintln(os.Stdout, partOne)
	case 2:
		_, err = fmt.Fprintln(os.Stdout, partTwo)
	default:
		_, err = fmt.Fprintf(os.Stdout, "Part One: %d\nPart Two: %d\n", partOne, partTwo)
	}
	return err
}

func main() {
	part := flag.Int("part", 0, "puzzle part (0 for both, 1 or 2 for one part)")
	flag.Parse()
	if err := run(*part, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
