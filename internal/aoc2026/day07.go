package aoc2026

import (
	"fmt"
	"io"
	"iter"
	"slices"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/grid"
	"github.com/jacoelho/advent-of-code-go/pkg/linear"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

type shovelTokenKind uint8

const (
	tokenName shovelTokenKind = iota
	tokenVector
	tokenIs
	tokenAt
	tokenFrom
	tokenBetween
	tokenAnd
)

var shovelKeywords = map[string]shovelTokenKind{
	"is":      tokenIs,
	"at":      tokenAt,
	"from":    tokenFrom,
	"between": tokenBetween,
	"and":     tokenAnd,
}

type shovelToken struct {
	kind shovelTokenKind
	text string
}

type shovelLexer struct {
	input []byte
	start int
	pos   int
	yield func(shovelToken) bool
}

type shovelLexState func(*shovelLexer) shovelLexState

func lexShovel(line []byte) iter.Seq[shovelToken] {
	return func(yield func(shovelToken) bool) {
		l := &shovelLexer{input: line, yield: yield}
		for state := lexShovelSpace; state != nil; state = state(l) {
		}
	}
}

func (l *shovelLexer) emit(kind shovelTokenKind) bool {
	ok := l.yield(shovelToken{kind: kind, text: string(l.input[l.start:l.pos])})
	l.start = l.pos
	return ok
}

func isUpper(c byte) bool { return 'A' <= c && c <= 'Z' }
func isLower(c byte) bool { return 'a' <= c && c <= 'z' }
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
func isSign(c byte) bool  { return c == '+' || c == '-' }
func isSpace(c byte) bool { return c == ' ' }
func isComma(c byte) bool { return c == ',' }

func (l *shovelLexer) acceptOne(valid func(byte) bool) {
	if l.pos < len(l.input) && valid(l.input[l.pos]) {
		l.pos++
	}
}

func (l *shovelLexer) acceptRun(valid func(byte) bool) {
	for l.pos < len(l.input) && valid(l.input[l.pos]) {
		l.pos++
	}
}

func lexShovelSpace(l *shovelLexer) shovelLexState {
	l.acceptRun(isSpace)
	l.start = l.pos
	if l.pos == len(l.input) {
		return nil
	}
	switch c := l.input[l.pos]; {
	case isUpper(c):
		return lexShovelName
	case isLower(c):
		return lexShovelKeyword
	case isSign(c) || isDigit(c):
		return lexShovelVector
	default:
		panic(fmt.Sprintf("unexpected %q in %q", c, l.input))
	}
}

func lexShovelName(l *shovelLexer) shovelLexState {
	l.acceptRun(isUpper)
	if !l.emit(tokenName) {
		return nil
	}
	return lexShovelSpace
}

func lexShovelKeyword(l *shovelLexer) shovelLexState {
	l.acceptRun(isLower)
	kind, ok := shovelKeywords[string(l.input[l.start:l.pos])]
	if !ok {
		panic(fmt.Sprintf("unknown keyword %q in %q", l.input[l.start:l.pos], l.input))
	}
	if !l.emit(kind) {
		return nil
	}
	return lexShovelSpace
}

func lexShovelVector(l *shovelLexer) shovelLexState {
	l.acceptOne(isSign)
	l.acceptRun(isDigit)
	l.acceptOne(isComma)
	l.acceptOne(isSign)
	l.acceptRun(isDigit)
	if !l.emit(tokenVector) {
		return nil
	}
	return lexShovelSpace
}

type axis func(grid.Position2D[int]) int

type placement interface {
	equation(name linear.Var[string], along axis) linear.Equation[string]
}

type fixedAt struct {
	at grid.Position2D[int]
}

func (p fixedAt) equation(name linear.Var[string], along axis) linear.Equation[string] {
	return name.Scale(1).Equate(along(p.at))
}

type offsetFrom struct {
	offset grid.Position2D[int]
	from   string
}

func (p offsetFrom) equation(name linear.Var[string], along axis) linear.Equation[string] {
	return name.Scale(1).Add(linear.Variable(p.from).Scale(-1)).Equate(along(p.offset))
}

type midpoint struct {
	a, b string
}

func (p midpoint) equation(name linear.Var[string], along axis) linear.Equation[string] {
	return name.Scale(2).Add(linear.Variable(p.a).Scale(-1)).Add(linear.Variable(p.b).Scale(-1)).Equate(0)
}

type shovelRule struct {
	name  string
	place placement
}

func parseShovelRule(tokens []shovelToken) (shovelRule, error) {
	rule := shovelRule{name: tokens[0].text}
	switch qualifier := tokens[2]; qualifier.kind {
	case tokenAt:
		at, err := grid.ParsePosition2D[int](tokens[3].text)
		rule.place = fixedAt{at: at}
		return rule, err
	case tokenVector:
		offset, err := grid.ParsePosition2D[int](qualifier.text)
		rule.place = offsetFrom{offset: offset, from: tokens[4].text}
		return rule, err
	case tokenBetween:
		rule.place = midpoint{a: tokens[3].text, b: tokens[5].text}
		return rule, nil
	default:
		return rule, fmt.Errorf("unexpected qualifier %q", qualifier.text)
	}
}

func readShovelRules(r io.Reader) ([]shovelRule, error) {
	var tokens []shovelToken
	s := scanner.NewScanner(r, func(line []byte) (shovelRule, error) {
		tokens = slices.AppendSeq(tokens[:0], lexShovel(line))
		return parseShovelRule(tokens)
	})
	return slices.Collect(s.Values()), s.Err()
}

func shovelVariables(rules []shovelRule) []linear.Var[string] {
	seen := collections.NewSet[string]()
	var vars []linear.Var[string]
	declare := func(name string) {
		if !seen.Contains(name) {
			seen.Add(name)
			vars = append(vars, linear.Variable(name))
		}
	}
	for _, rule := range rules {
		declare(rule.name)
		switch p := rule.place.(type) {
		case offsetFrom:
			declare(p.from)
		case midpoint:
			declare(p.a)
			declare(p.b)
		}
	}
	return vars
}

func solveShovelAxis(rules []shovelRule, along axis, target string) (int, error) {
	system := linear.NewSystem(shovelVariables(rules)...)
	for _, rule := range rules {
		system.Add(rule.place.equation(linear.Variable(rule.name), along))
	}
	solution, err := system.Solve()
	if err != nil {
		return 0, err
	}
	value, err := solution.Value(linear.Variable(target))
	if err != nil {
		return 0, err
	}
	if !value.IsInt() {
		return 0, fmt.Errorf("%s is not on an integer coordinate", target)
	}
	return int(value.Numerator().Int64()), nil
}

func locate(r io.Reader, target string) (string, error) {
	rules, err := readShovelRules(r)
	if err != nil {
		return "", err
	}
	x, err := solveShovelAxis(rules, grid.Position2D[int].GetX, target)
	if err != nil {
		return "", err
	}
	y, err := solveShovelAxis(rules, grid.Position2D[int].GetY, target)
	return fmt.Sprintf("%d,%d", x, y), err
}

func day07p01(r io.Reader) (string, error) {
	return locate(r, "SHOVEL")
}

func day07p02(r io.Reader) (string, error) {
	return locate(r, "X")
}
