package aoc2015

import (
	"fmt"
	"io"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jacoelho/advent-of-code-go/pkg/collections"
	"github.com/jacoelho/advent-of-code-go/pkg/scanner"
)

type medicineRule struct{ from, to string }

func readMedicine(r io.Reader) ([]medicineRule, string, error) {
	blocks, err := scanner.ReadBlocks(r)
	if err != nil {
		return nil, "", err
	}
	if len(blocks) < 2 || len(blocks[0]) == 0 {
		return nil, "", fmt.Errorf("missing replacements or medicine molecule")
	}
	rules := make([]medicineRule, 0, len(blocks[0]))
	for _, line := range blocks[0] {
		from, to, ok := strings.Cut(line, " => ")
		if !ok || from == "" || to == "" || strings.ContainsAny(from+to, " \t") {
			return nil, "", fmt.Errorf("invalid replacement %q", line)
		}
		rules = append(rules, medicineRule{from, to})
	}
	molecule := slices.Concat(blocks[1:]...)
	if len(molecule) != 1 || strings.ContainsAny(molecule[0], " \t") {
		return nil, "", fmt.Errorf("want one medicine molecule without whitespace, got %q", molecule)
	}
	return rules, molecule[0], nil
}

func medicineProducts(molecule string, rules []medicineRule) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, rule := range rules {
			for start := 0; start <= len(molecule)-len(rule.from); {
				position := strings.Index(molecule[start:], rule.from)
				if position < 0 {
					break
				}
				position += start
				if !yield(molecule[:position] + rule.to + molecule[position+len(rule.from):]) {
					return
				}
				start = position + 1
			}
		}
	}
}

func day19p01(r io.Reader) (string, error) {
	rules, molecule, err := readMedicine(r)
	if err != nil {
		return "", err
	}
	products := collections.NewSetFromIter(medicineProducts(molecule, rules))
	return strconv.Itoa(products.Len()), nil
}

func medicineAtoms(molecule string) ([]string, bool) {
	if molecule == "e" {
		return []string{"e"}, true
	}
	var atoms []string
	for i := 0; i < len(molecule); {
		start := i
		if molecule[i] < 'A' || molecule[i] > 'Z' {
			return nil, false
		}
		i++
		if i < len(molecule) && molecule[i] >= 'a' && molecule[i] <= 'z' {
			i++
		}
		atoms = append(atoms, molecule[start:i])
	}
	return atoms, len(atoms) > 0
}

func medicineGrammar(rules []medicineRule, molecule string) (map[string]int, [][]string, []string, bool) {
	target, ok := medicineAtoms(molecule)
	if !ok {
		return nil, nil, nil, false
	}
	ids := map[string]int{"e": 0}
	add := func(atom string) {
		if _, exists := ids[atom]; !exists {
			ids[atom] = len(ids)
		}
	}
	for _, atom := range target {
		add(atom)
	}
	right := make([][]string, len(rules))
	for i, rule := range rules {
		left, valid := medicineAtoms(rule.from)
		if !valid || len(left) != 1 {
			return nil, nil, nil, false
		}
		atoms, valid := medicineAtoms(rule.to)
		if !valid {
			return nil, nil, nil, false
		}
		add(rule.from)
		for _, atom := range atoms {
			add(atom)
		}
		right[i] = atoms
	}
	// Only use atom parsing when every literal rule match must coincide with an atom.
	for _, rule := range rules {
		for atom := range ids {
			if atom != rule.from && strings.Contains(atom, rule.from) {
				return nil, nil, nil, false
			}
		}
	}
	return ids, right, target, true
}

type medicineBinaryRule struct{ parent, left, right, cost int }

type medicineUnitRule struct{ parent, child int }

const medicineNoDerivation = math.MaxInt / 4

func binarizeMedicineRules(rules []medicineRule, ids map[string]int, right [][]string) ([]medicineBinaryRule, []medicineUnitRule, int) {
	var binary []medicineBinaryRule
	var units []medicineUnitRule
	symbols := len(ids)
	for i, rule := range rules {
		parent := ids[rule.from]
		rhs := right[i]
		if len(rhs) == 1 {
			units = append(units, medicineUnitRule{parent, ids[rhs[0]]})
			continue
		}
		cost := 1
		for j := range len(rhs) - 2 {
			binary = append(binary, medicineBinaryRule{parent, ids[rhs[j]], symbols, cost})
			parent = symbols
			symbols++
			cost = 0
		}
		binary = append(binary, medicineBinaryRule{parent, ids[rhs[len(rhs)-2]], ids[rhs[len(rhs)-1]], cost})
	}
	return binary, units, symbols
}

func medicineUnitClosure(units []medicineUnitRule, symbols int) [][]int {
	unit := make([][]int, symbols)
	for parent := range unit {
		unit[parent] = make([]int, symbols)
		for child := range symbols {
			unit[parent][child] = medicineNoDerivation
		}
		unit[parent][parent] = 0
	}
	for _, rule := range units {
		unit[rule.parent][rule.child] = min(unit[rule.parent][rule.child], 1)
	}
	for through := range symbols {
		for parent := range symbols {
			for child := range symbols {
				unit[parent][child] = min(unit[parent][child], unit[parent][through]+unit[through][child])
			}
		}
	}
	return unit
}

func keepCheaper(costs map[int]int, symbol, cost int) {
	if previous, exists := costs[symbol]; !exists || cost < previous {
		costs[symbol] = cost
	}
}

type medicineChart struct {
	width  int
	cells  []map[int]int
	byLeft [][]medicineBinaryRule
	unit   [][]int
}

func (chart medicineChart) span(start, end int) map[int]int {
	return chart.cells[start*chart.width+end]
}

func (chart medicineChart) splitCosts(costs map[int]int, start, split, end int) {
	right := chart.span(split, end)
	for left, leftCost := range chart.span(start, split) {
		for _, rule := range chart.byLeft[left] {
			if rightCost, exists := right[rule.right]; exists {
				keepCheaper(costs, rule.parent, leftCost+rightCost+rule.cost)
			}
		}
	}
}

func (chart medicineChart) applyUnitRules(costs map[int]int) {
	for child, cost := range costs {
		for parent := range chart.unit {
			if chart.unit[parent][child] != medicineNoDerivation {
				keepCheaper(costs, parent, cost+chart.unit[parent][child])
			}
		}
	}
}

func medicineParseCost(rules []medicineRule, ids map[string]int, right [][]string, target []string) (int, error) {
	binary, units, symbols := binarizeMedicineRules(rules, ids, right)
	byLeft := make([][]medicineBinaryRule, symbols)
	for _, rule := range binary {
		byLeft[rule.left] = append(byLeft[rule.left], rule)
	}
	width := len(target) + 1
	chart := medicineChart{
		width:  width,
		cells:  make([]map[int]int, width*width),
		byLeft: byLeft,
		unit:   medicineUnitClosure(units, symbols),
	}
	for length := 1; length <= len(target); length++ {
		for start := 0; start+length <= len(target); start++ {
			end := start + length
			costs := make(map[int]int)
			if length == 1 {
				costs[ids[target[start]]] = 0
			}
			for split := start + 1; split < end; split++ {
				chart.splitCosts(costs, start, split, end)
			}
			chart.applyUnitRules(costs)
			chart.cells[start*width+end] = costs
		}
	}

	if cost, ok := chart.span(0, len(target))[ids["e"]]; ok {
		return cost, nil
	}
	return 0, fmt.Errorf("medicine molecule is unreachable from e")
}

func medicineLiteralCost(rules []medicineRule, target string) (int, error) {
	reversed := make([]medicineRule, len(rules))
	for i, rule := range rules {
		if len(rule.from) > len(rule.to) {
			return 0, fmt.Errorf("literal search requires noncontracting rules: %s => %s", rule.from, rule.to)
		}
		reversed[i] = medicineRule{rule.to, rule.from}
	}
	type step struct {
		molecule string
		cost     int
	}
	queue := collections.NewDeque[step](16)
	queue.PushBack(step{target, 0})
	seen := collections.NewSet(target)
	for queue.Size() > 0 {
		current, _ := queue.PopFront()
		if current.molecule == "e" {
			return current.cost, nil
		}
		for next := range medicineProducts(current.molecule, reversed) {
			if seen.Contains(next) {
				continue
			}
			seen.Add(next)
			queue.PushBack(step{next, current.cost + 1})
		}
	}
	return 0, fmt.Errorf("medicine molecule is unreachable from e")
}

func day19p02(r io.Reader) (string, error) {
	rules, molecule, err := readMedicine(r)
	if err != nil {
		return "", err
	}
	if molecule == "e" {
		return "0", nil
	}
	var cost int
	if ids, right, target, ok := medicineGrammar(rules, molecule); ok {
		cost, err = medicineParseCost(rules, ids, right, target)
	} else {
		cost, err = medicineLiteralCost(rules, molecule)
	}
	if err != nil {
		return "", err
	}
	return strconv.Itoa(cost), nil
}
