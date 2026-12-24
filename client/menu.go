package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"id_bogy/internal/iff"
)

// Keys that are not characters.
const (
	keyUp rune = -1 - iota
	keyDown
	keyLeft
	keyRight
	keyEnter
	keyEscape
	keyBackspace
)

// The rows of the menu. After rowKinds comes one row for each of iff.Kinds.
const (
	rowPort = iota
	rowShow
	rowFrom
	rowTo
	rowSpeech
	rowVoice
	rowUpdates
	rowInterval
	rowKinds
)

var (
	showModes = []string{"all ranges", "within", "beyond", "between", "outside"}
	updates   = []string{"realtime", "at an interval", "on change"}
	genders   = []string{"", "male", "female"} // "" is the system's own voice
)

const (
	rangeStep    = 5.0 // nautical miles
	intervalStep = 5   // seconds
)

type voiceMaker func(gender string) (sayFunc, error)

// Menu changes the settings while the program runs. The window and text mode
// share it. Use it from one goroutine at a time.
type Menu struct {
	listener  *Listener
	announcer *Announcer
	newVoice  voiceMaker

	show     string  // one of showModes
	from, to float64 // kept while show does not use them
	speak    bool
	gender   string
	kinds    []string // read aloud; never empty
	update   string   // one of updates
	seconds  int      // between reports; kept while update does not use it

	disabled bool // no keyboard to use it with
	open     bool
	row      int
	edit     string // number being typed
	message  string // result of the last change
}

func NewMenu(l *Listener, a *Announcer, newVoice voiceMaker, f RangeFilter, speak bool, gender string, kinds []string, every time.Duration) *Menu {
	m := &Menu{listener: l, announcer: a, newVoice: newVoice, show: "all ranges", from: 10, to: 40,
		speak: speak, gender: gender, kinds: slices.Clone(kinds),
		update: "at an interval", seconds: int(defaultUpdate / time.Second)}
	switch every {
	case realtime:
		m.update = "realtime"
	case onChange:
		m.update = "on change"
	default:
		m.seconds = int(every / time.Second)
	}
	if len(kinds) == 0 {
		m.kinds = slices.Clone(iff.Kinds)
	}
	if f.set {
		m.to = f.max
		switch {
		case f.min > 0 && f.out:
			m.show, m.from = "outside", f.min
		case f.min > 0:
			m.show, m.from = "between", f.min
		case f.out:
			m.show = "beyond"
		default:
			m.show = "within"
		}
		m.from = min(m.from, m.to/2) // so that switching to "between" works
		if f.min > 0 {
			m.from = f.min
		}
	}
	return m
}

func (m *Menu) usesFrom() bool { return m.show == "between" || m.show == "outside" }

// Filter is the range filter chosen in the menu.
func (m *Menu) Filter() RangeFilter {
	if m.show == "all ranges" {
		return RangeFilter{}
	}
	f := RangeFilter{set: true, out: m.show == "beyond" || m.show == "outside", max: m.to}
	if m.usesFrom() {
		f.min = m.from
	}
	return f
}

// rows lists the rows that matter with the current settings.
func (m *Menu) rows() []int {
	rows := []int{rowPort, rowShow}
	if m.usesFrom() {
		rows = append(rows, rowFrom)
	}
	if m.show != "all ranges" {
		rows = append(rows, rowTo)
	}
	rows = append(rows, rowSpeech)
	if m.speak {
		rows = append(rows, rowVoice, rowUpdates)
		if m.update == "at an interval" {
			rows = append(rows, rowInterval)
		}
		for i := range iff.Kinds {
			rows = append(rows, rowKinds+i)
		}
	}
	return rows
}

func isNumber(row int) bool {
	return row == rowPort || row == rowFrom || row == rowTo || row == rowInterval
}

// Key handles a character or one of the keys above.
func (m *Menu) Key(k rune) {
	k = unicode.ToLower(k)
	if !m.open {
		if k == 'm' {
			m.open, m.message = true, ""
		}
		return
	}
	switch {
	case k == 'm':
		m.commit()
		m.open = false
	case k == keyEscape:
		if m.edit == "" {
			m.open = false
		}
		m.edit = ""
	case k == keyUp || k == keyDown:
		rows := m.rows()
		step := 1
		if k == keyUp {
			step = len(rows) - 1
		}
		m.choose(rows[(slices.Index(rows, m.row)+step)%len(rows)])
	case k == keyLeft:
		m.change(-1)
	case k == keyRight:
		m.change(1)
	case k == keyEnter || k == ' ':
		if isNumber(m.row) {
			m.commit()
		} else {
			m.change(1)
		}
	case k == keyBackspace:
		if m.edit != "" {
			m.edit = m.edit[:len(m.edit)-1]
		}
	case isNumber(m.row) && len(m.edit) < 6 && (k >= '0' && k <= '9' || k == '.' && (m.row == rowFrom || m.row == rowTo)):
		m.edit += string(k)
		m.message = ""
	}
}

// choose selects a row, and first applies a number typed in the row before.
func (m *Menu) choose(row int) {
	if row != m.row {
		m.message = ""
		m.commit()
	}
	m.row = row
}

// commit applies the number being typed.
func (m *Menu) commit() {
	if m.edit == "" {
		return
	}
	n, err := strconv.ParseFloat(m.edit, 64)
	m.edit = ""
	if err != nil {
		m.message = "That is not a number."
		return
	}
	m.setNumber(n)
}

func (m *Menu) setNumber(n float64) {
	m.message = ""
	if m.row == rowPort {
		if int(n) == m.listener.port {
			return
		}
		if err := m.listener.SetPort(int(n)); err != nil {
			m.message = err.Error()
			return
		}
		m.message = "Set the same port in DCS: Options > SPECIAL > Id_Bogy."
		return
	}
	if m.row == rowInterval {
		if most := int(maxUpdate / time.Second); n < 1 || int(n) > most {
			m.message = fmt.Sprintf("Use 1 to %d seconds.", most)
			return
		}
		m.seconds = int(n)
		m.announcer.SetUpdate(m.every())
		return
	}
	from, to := m.from, m.to
	if m.row == rowFrom {
		from = n
	} else {
		to = n
	}
	switch {
	case to <= 0:
		m.message = "The limit must be more than 0."
	case m.usesFrom() && from >= to:
		m.message = `"From" must be less than "To".`
	default:
		m.from, m.to = from, to
		m.announcer.SetFilter(m.Filter())
	}
}

// change moves the selected setting one step back (-1) or forward (1).
func (m *Menu) change(step int) {
	if m.edit != "" {
		m.commit()
		if m.message != "" && m.row != rowPort {
			return // the typed number was refused
		}
	}
	m.message = ""
	switch m.row {
	case rowPort:
		m.setNumber(float64(m.listener.port + step))
	case rowFrom:
		m.setNumber(max(m.from+float64(step)*rangeStep, 0))
	case rowTo:
		m.setNumber(max(m.to+float64(step)*rangeStep, 0))
	case rowInterval:
		m.setNumber(float64(max(m.seconds+step*intervalStep, 1)))
	case rowUpdates:
		m.update = next(updates, m.update, step)
		m.announcer.SetUpdate(m.every())
	case rowShow:
		m.show = next(showModes, m.show, step)
		if m.usesFrom() && m.from >= m.to {
			m.from = 0
		}
		m.announcer.SetFilter(m.Filter())
	case rowSpeech:
		m.setSpeech(!m.speak, m.gender)
	case rowVoice:
		m.setSpeech(true, next(genders, m.gender, step))
	default:
		kind := iff.Kinds[m.row-rowKinds]
		var kinds []string
		for _, k := range iff.Kinds { // keep them in this order
			if slices.Contains(m.kinds, k) != (k == kind) {
				kinds = append(kinds, k)
			}
		}
		if len(kinds) == 0 {
			m.message = `At least one kind is needed. To hear nothing, turn off "Read aloud".`
			return
		}
		m.kinds = kinds
		m.announcer.SetKinds(kinds)
	}
}

// every is the interval chosen in the menu, realtime or onChange.
func (m *Menu) every() time.Duration {
	switch m.update {
	case "realtime":
		return realtime
	case "on change":
		return onChange
	}
	return time.Duration(m.seconds) * time.Second
}

func (m *Menu) setSpeech(speak bool, gender string) {
	var say sayFunc
	if speak {
		var err error
		if say, err = m.newVoice(gender); err != nil {
			m.message = err.Error()
			return
		}
	}
	m.speak, m.gender = speak, gender
	m.announcer.SetVoice(say)
}

func next(list []string, current string, step int) string {
	return list[(slices.Index(list, current)+step+len(list))%len(list)]
}

func (m *Menu) labelAndValue(row int) (label, value string) {
	switch row {
	case rowPort:
		label, value = "UDP port", strconv.Itoa(m.listener.port)
	case rowShow:
		label, value = "Show contacts", m.show
	case rowFrom:
		label, value = "  From (nm)", fmt.Sprintf("%g", m.from)
	case rowTo:
		label, value = "  To (nm)", fmt.Sprintf("%g", m.to)
		if !m.usesFrom() {
			label = "  Limit (nm)"
		}
	case rowSpeech:
		label, value = "Read aloud", onOff(m.speak)
	case rowVoice:
		label, value = "  Voice", m.gender
		if value == "" {
			value = "system default"
		}
	case rowUpdates:
		label, value = "  Report", m.update
	case rowInterval:
		label, value = "  Every (s)", strconv.Itoa(m.seconds)
	default:
		kind := iff.Kinds[row-rowKinds]
		label, value = "  Read "+kind, onOff(slices.Contains(m.kinds, kind))
	}
	if row == m.row && m.edit != "" {
		value = m.edit + "_"
	}
	return label, value
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

const (
	menuArrow      = 18 // column of "<"
	menuValueWidth = 14
)

// Lines shows the menu with the status, or how to open it.
func (m *Menu) Lines(status string) []line {
	if m.disabled {
		return nil
	}
	if !m.open {
		return []line{{text: "[M] Menu", click: func(int) { m.Key('m') }}}
	}
	lines := []line{{text: "[M] Close menu   Up/Down: choose   Left/Right: change   Numbers: type, Enter", click: func(int) { m.Key('m') }}}
	for _, row := range m.rows() {
		label, value := m.labelAndValue(row)
		lines = append(lines, line{
			text:     fmt.Sprintf(" %-*s< %-*s >", menuArrow-1, label, menuValueWidth, value),
			selected: row == m.row,
			click:    func(column int) { m.click(row, column) },
		})
	}
	lines = append(lines, line{text: " Status: " + status})
	// Always present, so that the table does not move when a message appears.
	message := []rune(strings.Join(strings.Fields(m.message), " "))
	return append(lines, line{text: " " + string(message[:min(len(message), tableWidth-1)])})
}

// click selects a row. Clicking an arrow, or a value that is not a number,
// changes it too.
func (m *Menu) click(row, column int) {
	m.choose(row)
	right := menuArrow + menuValueWidth + 3 // column of ">"
	switch {
	case column >= menuArrow-1 && column <= menuArrow+1:
		m.change(-1)
	case column >= right-1 && column <= right+1, column > menuArrow && column < right && !isNumber(row):
		m.change(1)
	}
}
