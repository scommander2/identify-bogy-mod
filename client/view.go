package main

// view tells which contacts are on the display. The table and speech both use it,
// so only contacts that can be seen are read out.
type view struct {
	first   int  // contacts scrolled off the top
	rows    int  // contacts that fit; 0 until the display is drawn, for no limit
	columns bool // each kind has its own column, with its own rows
	width   int  // of the display, in characters; only used with columns
}

// start is the first row shown of a list. A list never scrolls past its end, so
// in a short column the last contacts stay in view.
func (v view) start(count int) int { return max(min(v.first, count-v.rows), 0) }

// visible returns the contacts on the display, in the same order.
func (v view) visible(contacts []Contact) []Contact {
	if v.rows <= 0 {
		return contacts
	}
	column := func(c Contact) string {
		if v.columns {
			return c.IFF
		}
		return ""
	}
	count, row := map[string]int{}, map[string]int{}
	for _, c := range contacts {
		count[column(c)]++
	}
	var list []Contact
	for _, c := range contacts {
		k := column(c)
		if first := v.start(count[k]); row[k] >= first && row[k] < first+v.rows {
			list = append(list, c)
		}
		row[k]++
	}
	return list
}

// ofKind returns the contacts in the column of a kind.
func ofKind(contacts []Contact, kind string) []Contact {
	var list []Contact
	for _, c := range contacts {
		if c.IFF == kind {
			list = append(list, c)
		}
	}
	return list
}

const (
	columnType    = 16 // shortest width for the type of aircraft
	columnTypeMax = 24
	columnWidth   = columnType + 25 // see columnLines
	columnGap     = 2
)

// columnsWidth is the width needed to give each shown kind its own column, or 0
// if there is only one kind.
func columnsWidth(f Filter) int {
	n := len(f.Shown())
	if n < 2 {
		return 0
	}
	return n*(columnWidth+columnGap) - columnGap
}

// useColumns tells whether the display is wide enough.
func useColumns(f Filter, width int) bool {
	need := columnsWidth(f)
	return need > 0 && width >= need
}
