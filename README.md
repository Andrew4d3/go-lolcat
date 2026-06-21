# go-lolcat

A lolcat CLI clone written in Go. Reads text from stdin and prints each character in rainbow colors using ANSI escape codes.

Part of the [Build Your Own X](https://github.com/codecrafters-io/build-your-own-x) challenges.

## Usage

```sh
echo "hello world" | go run main.go
fortune | go run main.go
cat somefile.txt | go run main.go
```

## What we built

A Unix pipe tool that:
- Reads from stdin character by character using `bufio.NewReader` and `ReadRune()`
- Detects end of input via `io.EOF`
- Colorizes each visible character using ANSI RGB escape codes
- Cycles through rainbow colors using sine waves
- Skips incrementing the color counter on whitespace, so the rainbow spreads evenly across visible characters

## Concepts learned

### ANSI escape codes
Terminals support color via special escape sequences. The format for RGB color is:
```
\033[38;2;R;G;Bm
```
And to reset back to default:
```
\033[0m
```

### Runes
In Go, a `rune` represents a single Unicode character. It's like a `char` in other languages but supports the full Unicode range. Use `%c` to print a rune with `fmt.Printf`.

### Sine waves for color cycling
`math.Sin()` returns a value between -1 and 1 that cycles smoothly and repeatedly. We use it to generate smooth RGB color transitions as we move through characters:

```go
func rgb(i int) (int, int, int) {
    var f = 0.1
    return int(math.Sin(f*float64(i)+0)*127 + 128),
        int(math.Sin(f*float64(i)+2*math.Pi/3)*127 + 128),
        int(math.Sin(f*float64(i)+4*math.Pi/3)*127 + 128)
}
```

- `* 127 + 128` scales the -1~1 output to the 0~255 RGB range
- The phase shifts (`2π/3`, `4π/3`) space R, G, B evenly (120° apart) around the color wheel so they peak at different positions, creating a rainbow effect

### Reading from stdin
```go
reader := bufio.NewReader(os.Stdin)
c, _, err := reader.ReadRune()
if err == io.EOF {
    break
}
```

### Whitespace detection
```go
if !unicode.IsSpace(c) {
    i++
}
```
`unicode.IsSpace()` returns true for spaces, newlines, tabs, etc. By only incrementing the color counter on visible characters, the rainbow spreads evenly across the text.
