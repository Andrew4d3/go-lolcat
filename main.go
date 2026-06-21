package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"unicode"
)

const CHANGE_COLOR_PREFIX = "\033[38;2;"
const RESET_COLOR_MARKER = "\033[0m"

func main() {
	reader := bufio.NewReader(os.Stdin)
	i := 0

	for {
		c, _, err := reader.ReadRune()

		if err == io.EOF {
			break
		}

		r, g, b := rgb(i)

		fmt.Printf(CHANGE_COLOR_PREFIX+"%d;%d;%dm%c"+RESET_COLOR_MARKER, r, g, b, c)

		if !unicode.IsSpace(c) {
			i++
		}
	}

	fmt.Printf("\n")

}

func rgb(i int) (int, int, int) {
	var f = 0.1
	return int(math.Sin(f*float64(i)+0)*127 + 128),
		int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
		int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}
