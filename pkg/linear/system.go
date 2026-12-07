// Package linear builds and solves exact rational linear systems.
//
// Declare unknowns with Variable and NewSystem, compose immutable expressions
// with Var.Scale and Expr.Add, and record equations with System.Add. Solve
// identifies free variables and expresses every declared variable in terms of
// them; callers never handle pivot or column indexes. A free variable is an
// original unknown whose value parameterises the solution family, not an
// unknown marked free before solving.
//
// Rat is the arithmetic type throughout. Scale and Equate convert signed
// integers exactly; ScaleRat and EquateRat accept computed or
// arbitrary-precision rationals.
//
// Elimination is sparse and exact; cost grows with fill-in and the bit length
// of intermediate values.
package linear

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// ErrInconsistent means the equations have no rational solution.
var ErrInconsistent = errors.New("inconsistent linear equations")

// ErrUndetermined means a variable's value depends on a free variable.
var ErrUndetermined = errors.New("undetermined variable")

// System collects equations over a fixed set of declared variables.
// Its zero value is a system with no variables. Add mutates the builder;
// builders must not be copied after use or mutated concurrently.
// Callers bound equation counts, variable counts and input sizes before building.
type System[K Key] struct {
	variables []Var[K] // Never mutated; solutions share it.
	equations []Equation[K]
	err       error
}

// NewSystem snapshots the declarations. Duplicate keys are reported by Solve.
func NewSystem[K Key](variables ...Var[K]) *System[K] {
	for column, variable := range variables {
		if slices.Contains(variables[:column], variable) {
			return &System[K]{err: fmt.Errorf("duplicate variable %v", variable.key)}
		}
	}
	return &System[K]{variables: slices.Clone(variables)}
}

// Add records equation and returns s.
func (s *System[K]) Add(equation Equation[K]) *System[K] {
	s.equations = append(s.equations, equation)
	return s
}

// Solve leaves s unchanged and returns an independent solution.
// Free variables are original variables chosen by declaration-order pivoting.
// A system without equations leaves every declared variable free.
// Solve reports duplicate declarations first, then the first equation in
// insertion order that references an undeclared variable, then ErrInconsistent
// when no rational solution exists.
func (s *System[K]) Solve() (*Solution[K], error) {
	if s.err != nil {
		return nil, s.err
	}
	columns := make(map[Var[K]]int, len(s.variables))
	for column, variable := range s.variables {
		columns[variable] = column
	}
	rows := make([]sparseRow, len(s.equations))
	for i, equation := range s.equations {
		entries := make([]entry, len(equation.terms))
		for j, term := range equation.terms {
			column, declared := columns[term.variable]
			if !declared {
				return nil, fmt.Errorf("equation %d: undeclared variable %v", i+1, term.variable.key)
			}
			entries[j] = entry{column: column, coefficient: term.coefficient}
		}
		slices.SortFunc(entries, func(a, b entry) int { return cmp.Compare(a.column, b.column) })
		rows[i] = sparseRow{entries: entries, rhs: equation.rhs}
	}
	pivots, consistent := rref(rows, len(s.variables))
	if !consistent {
		return nil, ErrInconsistent
	}
	var free []Var[K]
	expressions := make([]Expr[K], len(s.variables))
	for column, variable := range s.variables {
		pivot := pivots[column]
		if pivot == nil {
			free = append(free, variable)
			expressions[column] = variable.Scale(1)
			continue
		}
		expression := Expr[K]{constant: pivot.rhs}
		for _, e := range pivot.entries {
			if e.column != column {
				expression.terms = append(expression.terms, term[K]{
					variable: s.variables[e.column], coefficient: e.coefficient.Neg(),
				})
			}
		}
		// Expression terms use key order; public free variables keep declaration order.
		slices.SortFunc(expression.terms, func(a, b term[K]) int {
			return cmp.Compare(a.variable.key, b.variable.key)
		})
		expressions[column] = expression
	}
	return &Solution[K]{variables: s.variables, free: free, expressions: expressions}, nil
}
