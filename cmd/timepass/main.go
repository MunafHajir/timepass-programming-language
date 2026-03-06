package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/timepass-lang/timepass/pkg/interpreter"
	"github.com/timepass-lang/timepass/pkg/lexer"
	"github.com/timepass-lang/timepass/pkg/parser"
)

const version = "0.1.0"

const banner = `
  _____ _
 |_   _(_)_ __ ___   ___ _ __   __ _ ___ ___
   | | | | '_ ' _ \ / _ \ '_ \ / _' / __/ __|
   | | | | | | | | |  __/ |_) | (_| \__ \__ \
   |_| |_|_| |_| |_|\___| .__/ \__,_|___/___/
                         |_|
  The timepass programming language v` + version + `
  Type "help" for help, "exit" to quit
`

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		runREPL()
		return
	}

	switch args[0] {
	case "--version", "-v":
		fmt.Printf("timepass %s\n", version)
	case "--help", "-h":
		printHelp()
	case "run":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: timepass run <file.tp>")
			os.Exit(1)
		}
		runFile(args[1])
	default:
		// Treat as file path if it has .tp extension or exists
		runFile(args[0])
	}
}

// ── REPL ─────────────────────────────────────────────────────────────────────

func runREPL() {
	fmt.Print(banner)
	interp := interpreter.New()
	env := interp.GlobalEnv()

	scanner := bufio.NewScanner(os.Stdin)
	var multiLine strings.Builder
	depth := 0

	for {
		if depth > 0 {
			fmt.Print("... ")
		} else {
			fmt.Print(">>> ")
		}

		if !scanner.Scan() {
			fmt.Println("\nGoodbye!")
			break
		}

		line := scanner.Text()

		// REPL commands
		switch strings.TrimSpace(line) {
		case "exit", "quit":
			fmt.Println("Goodbye!")
			return
		case "help":
			printHelp()
			continue
		case "clear":
			fmt.Print("\033[H\033[2J")
			continue
		case "":
			if depth == 0 {
				continue
			}
		}

		multiLine.WriteString(line)
		multiLine.WriteString("\n")

		// Track brace depth for multi-line input
		for _, ch := range line {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
			}
		}

		if depth > 0 {
			continue
		}

		source := multiLine.String()
		multiLine.Reset()

		result := evalSource(source, interp, env)
		if result != nil {
			switch r := result.(type) {
			case *interpreter.Error:
				fmt.Fprintf(os.Stderr, "\x1b[31mError: %s\x1b[0m\n", r.Message)
			case *interpreter.Null:
				// don't print null for statements
			default:
				fmt.Println(result.Inspect())
			}
		}
	}
}

// ── File runner ───────────────────────────────────────────────────────────────

func runFile(path string) {
	if filepath.Ext(path) == "" {
		path += ".tp"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file %q: %v\n", path, err)
		os.Exit(1)
	}

	interp := interpreter.New()
	env := interp.GlobalEnv()

	result := evalSource(string(data), interp, env)
	if result != nil {
		if e, ok := result.(*interpreter.Error); ok {
			fmt.Fprintf(os.Stderr, "\x1b[31mError: %s\x1b[0m\n", e.Message)
			os.Exit(1)
		}
	}
}

// ── Shared evaluator ──────────────────────────────────────────────────────────

func evalSource(source string, interp *interpreter.Interpreter, env *interpreter.Environment) interpreter.Object {
	l := lexer.New(source)
	tokens, err := l.Tokenize()
	if err != nil {
		return &interpreter.Error{Message: err.Error()}
	}

	p := parser.New(tokens)
	prog, err := p.Parse()
	if err != nil {
		return &interpreter.Error{Message: err.Error()}
	}
	if len(p.Errors()) > 0 {
		return &interpreter.Error{Message: strings.Join(p.Errors(), "\n")}
	}

	return interp.EvalWithEnv(prog, env)
}

func printHelp() {
	fmt.Print(`
timepass - A fast, simple programming language

USAGE:
  timepass              Start the interactive REPL
  timepass run <file>   Run a .tp source file
  timepass <file>       Run a .tp source file (shorthand)
  timepass --version    Print version
  timepass --help       Print this help

REPL COMMANDS:
  help     Show this help
  clear    Clear the screen
  exit     Exit the REPL

LANGUAGE QUICK REFERENCE:

  Variables:
    let x = 10           // immutable
    var y = 20           // mutable
    let name: str = "hi" // with type annotation

  Functions:
    fun add(a, b) { return a + b }
    fun greet(name: str) -> str { return "Hello, " + name }

  Control flow:
    if x > 5 { ... } elif x == 5 { ... } else { ... }
    for i in range(10) { ... }
    for item in list { ... }
    while x > 0 { x -= 1 }

  Collections:
    let nums = [1, 2, 3]
    let m = {"key": "value"}
    nums[0]          // index
    m["key"]         // map access

  Structs:
    struct Point { x: int, y: int }
    let p = Point{x: 1, y: 2}
    p.x              // field access

  Goroutines + Channels:
    let ch = chan()
    go { ch <- 42 }
    let val = <-ch

  Built-ins:
    print, println, len, range, append, pop,
    type, int, float, str, bool,
    split, join, upper, lower, trim,
    abs, max, min, sqrt, pow, sort, reverse

  Comments:
    // This is a comment

`)
}
