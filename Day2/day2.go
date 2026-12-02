package main

import (
	"fmt"
	"io"
	"os"
)

const cycleLength = 6

// Positions start at 1 so zero can identify bytes outside the color cycle.
var colorPosition = [256]int8{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}
func forwardDistance(current, next int8) int64 {
	step := next - current
	if step <= 0 {
		step += cycleLength
	}
	return int64(step)
}
func rearrange(counts [cycleLength+1]int64) int64 {
	red := colorPosition['r']
	current := red 
	total := counts[red] * cycleLength
	// A repeat travels six steps. After exhausting a color, the farthest
	// remaining color is the first available one going backward in the cycle.
	for next := int8(cycleLength); next > red; next-- {
		count := counts[next]
		if count == 0 {
			continue
		}
		total += forwardDistance(current, next) + (count-1)*cycleLength
		current = next
	}
	return total
}
func distance(input io.Reader) (partOne,partTwo int64,err error) {
	current := colorPosition['r']
	var total, offset int64
	var counts [cycleLength + 1]int64
	var buffer [4096]byte

	for {
		n, err := input.Read(buffer[:])
		for i, instruction := range buffer[:n] {
			next := colorPosition[instruction]
			if next == 0 {
				switch instruction {
				case ' ', '\t', '\r', '\n':
					continue
				default:
					return 0, 0, fmt.Errorf("invalid instruction %q at byte %d", instruction, offset+int64(i)+1)
				}
			}

			total += forwardDistance(current, next)
			counts[next]++
			current = next
		}
		offset += int64(n)

		if err == io.EOF {
			return total,rearrange(counts), nil
		}
		if err != nil {
			return 0,0, err
		}
	}
}

func run(args []string) error {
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
		return fmt.Errorf("usage: day2 [input-file]")
	}

	partOne, partTwo, err := distance(input)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(os.Stdout,"Part One: %d\nPart Two: %d\n", partOne, partTwo)
	return err
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
