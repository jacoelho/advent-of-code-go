package linear

import (
	"cmp"
	"slices"
)

type entry struct {
	column      int
	coefficient Rat
}

// sparseRow holds only nonzero entries, sorted by column.
type sparseRow struct {
	entries []entry
	rhs     Rat
}

func (r sparseRow) coefficient(column int) (Rat, bool) {
	index, found := slices.BinarySearchFunc(r.entries, column, func(e entry, column int) int {
		return cmp.Compare(e.column, column)
	})
	if !found {
		return Rat{}, false
	}
	return r.entries[index].coefficient, true
}

func (r sparseRow) subtractScaled(factor Rat, other sparseRow) sparseRow {
	result := make([]entry, 0, len(r.entries)+len(other.entries))
	i, j := 0, 0
	for i < len(r.entries) || j < len(other.entries) {
		switch {
		case j == len(other.entries) || i < len(r.entries) && r.entries[i].column < other.entries[j].column:
			result = append(result, r.entries[i])
			i++
		case i == len(r.entries) || other.entries[j].column < r.entries[i].column:
			result = append(result, entry{column: other.entries[j].column, coefficient: factor.Mul(other.entries[j].coefficient).Neg()})
			j++
		default:
			if c := r.entries[i].coefficient.Sub(factor.Mul(other.entries[j].coefficient)); !c.IsZero() {
				result = append(result, entry{column: r.entries[i].column, coefficient: c})
			}
			i++
			j++
		}
	}
	return sparseRow{entries: result, rhs: r.rhs.Sub(factor.Mul(other.rhs))}
}

func (r sparseRow) divide(divisor Rat) sparseRow {
	entries := make([]entry, len(r.entries))
	for i, e := range r.entries {
		entries[i] = entry{column: e.column, coefficient: e.coefficient.Div(divisor)}
	}
	return sparseRow{entries: entries, rhs: r.rhs.Div(divisor)}
}

// rref returns pivot rows indexed by pivot column, nil for free columns.
// A column pivots exactly when it is independent of the columns before it,
// whatever the row order.
func rref(rows []sparseRow, columns int) (pivots []*sparseRow, consistent bool) {
	pivots = make([]*sparseRow, columns)
	holders := make([][]int, columns)
	hold := func(pivotColumn int, row sparseRow) {
		for _, e := range row.entries {
			if e.column != pivotColumn {
				holders[e.column] = append(holders[e.column], pivotColumn)
			}
		}
	}
	for _, row := range rows {
		var reducers []entry
		for _, e := range row.entries {
			if pivots[e.column] != nil {
				reducers = append(reducers, e)
			}
		}
		for _, e := range reducers {
			row = row.subtractScaled(e.coefficient, *pivots[e.column])
		}
		if len(row.entries) == 0 {
			if !row.rhs.IsZero() {
				return nil, false
			}
			continue
		}
		lead := row.entries[0]
		row = row.divide(lead.coefficient)
		for _, column := range holders[lead.column] {
			pivot := pivots[column]
			if factor, found := pivot.coefficient(lead.column); found {
				*pivot = pivot.subtractScaled(factor, row)
				hold(column, row)
			}
		}
		holders[lead.column] = nil
		hold(lead.column, row)
		pivots[lead.column] = &row
	}
	return pivots, true
}
