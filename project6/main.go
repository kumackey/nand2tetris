package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var symbolRegex = regexp.MustCompile(`^[a-zA-Z_.$:][a-zA-Z0-9_.$:]*$`)

type Symbol string

func NewSymbol(name string) (Symbol, error) {
	if !symbolRegex.MatchString(name) {
		return "", fmt.Errorf("invalid symbol: %s", name)
	}
	return Symbol(name), nil
}

type SymbolTable struct {
	table    map[Symbol]int
	location int
}

func (st *SymbolTable) Add(symbol Symbol) int {
	st.table[symbol] = st.location
	st.location++
	return st.location
}

func NewSymbolTable() *SymbolTable {
	s := func(name string) Symbol { return Symbol(name) }
	return &SymbolTable{
		table: map[Symbol]int{
			s("R0"): 0, s("R1"): 1, s("R2"): 2, s("R3"): 3,
			s("R4"): 4, s("R5"): 5, s("R6"): 6, s("R7"): 7,
			s("R8"): 8, s("R9"): 9, s("R10"): 10, s("R11"): 11,
			s("R12"): 12, s("R13"): 13, s("R14"): 14, s("R15"): 15,
			s("SP"):     0,     // Stack Pointer
			s("LCL"):    1,     // Local
			s("ARG"):    2,     // Argument
			s("THIS"):   3,     // This
			s("THAT"):   4,     // That
			s("SCREEN"): 16384, // Screen memory map
			s("KBD"):    24576, // Keyboard memory map
		},
		location: 16,
	}
}

type Instruction interface {
	ToBinary() string
}

type A int16

func (a A) ToBinary() string {
	return fmt.Sprintf("%s\n", strconv.FormatInt(int64(a), 2))
}

func parseAInstruction(line string, st *SymbolTable) (A, error) {
	symbol := line[1:]
	addr, err := strconv.Atoi(symbol)
	if err == nil {
		return A(addr), nil
	}
	sym, err := NewSymbol(symbol)
	if err != nil {
		return 0, err
	}
	val, ok := st.table[sym]
	if !ok {
		val = st.Add(sym)
	}
	return A(val), nil
}

type C struct {
	dest int
	comp int
	jump int
}

func (c C) ToBinary() string {
	return fmt.Sprintf(
		"111%s%s%s\n",
		strconv.FormatInt(int64(c.dest), 2),
		strconv.FormatInt(int64(c.comp), 2),
		strconv.FormatInt(int64(c.jump), 2),
	)
}

func parseCInstruction(line string, st *SymbolTable) (C, error) {
	// = がある場合
	if strings.Contains(line, "=") {

	}

	// ; がある場合
	if strings.Contains(line, "=") {

	}

	return C{}, nil
}

func parseLabel(line string, st *SymbolTable) error {
	label := line[:len(line)-1]
	sym, err := NewSymbol(label)
	if err != nil {
		return err
	}
	_, ok := st.table[sym]
	if ok {
		return nil
	}

	st.Add(sym)
	return nil
}

func parseLine(line string, st *SymbolTable) (Instruction, error) {
	if strings.HasPrefix(line, "@") {
		return parseAInstruction(line, st)
	}

	return parseCInstruction(line, st)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: assembler <file.asm>")
		os.Exit(1)
	}

	st := NewSymbolTable()

	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.Contains(line, ":") {
			parseLabel(line, st)
			continue
		}

		instruction, err := parseLine(line, st)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(instruction.ToBinary())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
