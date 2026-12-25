package main

import (
	"fmt"
	"math"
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
	keyPageUp
	keyPageDown
	keyHome
	keyEnd
	keyWheelUp // one step of the mouse wheel
	keyWheelDown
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
	markKinds = []string{"unknown", "neutral", "friendly", "hostile"}
	genders   = []string{"", "male", "female"} // "" is the system's own voice
)

const (
	rangeStep    = 5.0 // nautical miles
	intervalStep = 5   // seconds
	wheelStep    = 3   // contacts
)

type voiceMaker func(gender string) (sayFunc, error)

// Menu changes the settings while the program runs, scrolls the table and marks
// unknown contacts. The window and text mode
// share it. Use it from one goroutine at a time.
type Menu struct {
	listener  *Listener
	announcer *Announcer
	newVoice  voiceMaker

	show     string  // one of showModes
	from, to float64 // kept while show does not use them
	speak    bool
	gender   string
	hide     [4]bool  // kinds not shown; see Filter
	kinds    []string // read aloud if they are shown
	update   string   // one of updates
	seconds  int      // between reports; kept while update does not use it

	disabled bool // no keyboard to use it with
	open     bool
	row      int
	edit     string // number being typed
	message  string // result of the last change

	scroll int       // number of contacts scrolled off the top of the table
	view   view      // as last drawn
	follow bool      // scroll to the chosen contact at the next drawing
	table  []Contact // as last drawn, with those scrolled off
	chosen string    // ID of the contact to mark; it can be lost or off the display
}

func NewMenu(l *Listener, a *Announcer, newVoice voiceMaker, f Filter, speak bool, gender string, kinds []string, every time.Duration) *Menu {
	m := &Menu{listener: l, announcer: a, newVoice: newVoice, show: "all ranges", from: 10, to: 40,
		speak: speak, gender: gender, hide: f.hide, kinds: slices.Clone(kinds),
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
	a.SetKinds(m.reading())
	return m
}

func (m *Menu) usesFrom() bool { return m.show == "between" || m.show == "outside" }

// reading lists the kinds to read aloud: only those that are shown.
func (m *Menu) reading() []string {
	f := m.Filter()
	return slices.DeleteFunc(slices.Clone(m.kinds), f.hides)
}

// Filter is the range and the kinds to show, as chosen in the menu.
func (m *Menu) Filter() Filter {
	if m.show == "all ranges" {
		return Filter{hide: m.hide}
	}
	f := Filter{set: true, out: m.show == "beyond" || m.show == "outside", max: m.to, hide: m.hide}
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
	}
	for i := range iff.Kinds {
		rows = append(rows, rowKinds+i)
	}
	return rows
}

func isNumber(row int) bool {
	return row == rowPort || row == rowFrom || row == rowTo || row == rowInterval
}

// Key handles a character or one of the keys above.
func (m *Menu) Key(k rune) {
	k = unicode.ToLower(k)
	if m.scrollKey(k) {
		return
	}
	if !m.open {
		m.message = ""
		switch k {
		case 'm':
			m.open = true
		case 'h':
			m.mark("hostile")
		case 'n':
			m.mark("neutral")
		case 'f':
			m.mark("friendly")
		case 'u':
			m.mark("unknown")
		case keyEscape:
			m.chosen = ""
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

// scrollKey scrolls the table if k is a key for that. The arrows belong to the
// menu while it is open.
func (m *Menu) scrollKey(k rune) bool {
	switch {
	case k == keyUp && !m.open:
		m.chooseContact(-1)
	case k == keyDown && !m.open:
		m.chooseContact(1)
	case k == keyLeft && !m.open:
		m.chooseColumn(-1)
	case k == keyRight && !m.open:
		m.chooseColumn(1)
	case k == keyWheelUp:
		m.scroll -= wheelStep
	case k == keyWheelDown:
		m.scroll += wheelStep
	case k == keyPageUp:
		m.scroll -= m.view.rows
	case k == keyPageDown:
		m.scroll += m.view.rows
	case k == keyHome:
		m.scroll = 0
	case k == keyEnd:
		m.scroll = math.MaxInt32 // View limits it
	default:
		return false
	}
	return true
}

// View completes v, the size of the table, with the contacts scrolled off the top.
// It never scrolls past the last contact.
func (m *Menu) View(contacts []Contact, v view) view {
	m.table, m.view = contacts, v
	if c, ok := m.find(m.chosen); ok && m.follow {
		m.reveal(c)
	}
	m.follow = false
	longest := len(contacts)
	if v.columns {
		longest = 0
		for _, kind := range iff.Kinds {
			longest = max(longest, len(ofKind(contacts, kind)))
		}
	}
	m.scroll = max(min(m.scroll, longest-v.rows), 0)
	m.view.first = m.scroll
	return m.view
}

func (m *Menu) find(id string) (Contact, bool) {
	i := slices.IndexFunc(m.table, func(c Contact) bool { return c.ID == id })
	if id == "" || i < 0 {
		return Contact{}, false
	}
	return m.table[i], true
}

// onDisplay returns the contacts in view, including scrolling since the last drawing.
func (m *Menu) onDisplay() []Contact {
	v := m.view
	v.first = m.scroll
	return v.visible(m.table)
}

// chosenContact is the chosen contact, if it is on the display.
func (m *Menu) chosenContact() (Contact, bool) {
	c, ok := m.find(m.chosen)
	return c, ok && slices.Contains(m.onDisplay(), c)
}

// column returns the list that a contact is in: its kind, or the whole table.
func (m *Menu) column(kind string) []Contact {
	if m.view.columns {
		return ofKind(m.table, kind)
	}
	return m.table
}

// reveal scrolls as little as needed to show a contact.
func (m *Menu) reveal(c Contact) {
	list := m.column(c.IFF)
	v := m.view
	v.first = m.scroll
	i, first := slices.Index(list, c), v.start(len(list))
	if i < first {
		m.scroll = i
	} else if i >= first+v.rows {
		m.scroll = i - v.rows + 1
	}
}

// chooseFirst chooses the first contact on the display.
func (m *Menu) chooseFirst() {
	if list := m.onDisplay(); len(list) > 0 {
		m.chosen = list[0].ID
	}
}

// chooseContact moves up (-1) or down (1) in the table, or in the column of the
// chosen contact, and scrolls if needed. It starts at the top of the display.
func (m *Menu) chooseContact(step int) {
	m.message = ""
	c, ok := m.chosenContact()
	if !ok {
		m.chooseFirst()
		return
	}
	list := m.column(c.IFF)
	c = list[max(min(slices.Index(list, c)+step, len(list)-1), 0)]
	m.chosen = c.ID
	m.reveal(c)
}

// chooseColumn moves to the nearest column with contacts on the left (-1) or right
// (1), on the same row if possible.
func (m *Menu) chooseColumn(step int) {
	if !m.view.columns {
		return
	}
	m.message = ""
	c, ok := m.chosenContact()
	if !ok {
		m.chooseFirst()
		return
	}
	shown := m.onDisplay()
	row := slices.Index(ofKind(shown, c.IFF), c)
	for i := slices.Index(iff.Kinds, c.IFF) + step; i >= 0 && i < len(iff.Kinds); i += step {
		if list := ofKind(shown, iff.Kinds[i]); len(list) > 0 {
			m.chosen = list[min(row, len(list)-1)].ID
			return
		}
	}
}

// mark gives the chosen contact another IFF. It never changes one that the user
// cannot see.
func (m *Menu) mark(kind string) {
	if _, ok := m.chosenContact(); !ok {
		m.message = "Choose a contact first, with Up/Down or a click."
	} else if !m.listener.store.Mark(m.chosen, kind) {
		m.message = "Only unknown contacts can be marked."
	} else {
		m.follow = true // it can move to another column
	}
}

// Choosable highlights the chosen contact, and lets a click choose one. A click on
// the IFF of the chosen contact changes it, unless each kind has its own column.
func (m *Menu) Choosable(lines []line) []line {
	for i := range lines {
		if lines[i].cells != nil {
			m.Choosable(lines[i].cells)
		}
		id, kind := lines[i].contact, lines[i].iff
		if id == "" {
			continue
		}
		lines[i].selected = id == m.chosen
		lines[i].click = func(column int) {
			m.message = ""
			if !m.view.columns && id == m.chosen && column >= iffColumn && column < iffColumn+9 {
				m.mark(next(markKinds, kind, 1))
			}
			m.chosen = id
		}
	}
	return lines
}

// closedText is the line shown while the menu is closed.
func (m *Menu) closedText() string {
	help := "Up/Down: choose a contact   PgUp/PgDn: scroll"
	if m.message != "" {
		help = m.message
	} else if c, ok := m.chosenContact(); ok && (c.IFF == "unknown" || c.Marked) {
		help = "Mark as: [H] hostile  [N] neutral  [F] friendly  [U] unknown"
	} else if m.view.columns {
		help = "Arrows: choose a contact   PgUp/PgDn: scroll"
	}
	return "[M] Menu   " + help
}

// closedLine is the line shown while the menu is closed. Clicking a key in it, such
// as "[H] hostile", does the same as pressing it.
func (m *Menu) closedLine() line {
	text := m.closedText()
	return line{text: text, click: func(column int) {
		key := 'm'
		for _, k := range "hnfu" {
			if at := strings.Index(text, "["+string(unicode.ToUpper(k))+"]"); at >= 0 && column >= at {
				key = k
			}
		}
		m.Key(key)
	}}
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
		m.changeKind(m.row-rowKinds, step)
	}
}

// What the menu can do with a kind of contact.
const (
	kindRead   = "read aloud" // and shown; only while speech is on
	kindShown  = "shown"
	kindHidden = "hidden"
)

func (m *Menu) kindState(i int) string {
	switch {
	case m.hide[i]:
		return kindHidden
	case m.speak && slices.Contains(m.kinds, iff.Kinds[i]):
		return kindRead
	}
	return kindShown
}

func (m *Menu) changeKind(i, step int) {
	states := []string{kindShown, kindHidden}
	if m.speak {
		states = []string{kindRead, kindShown, kindHidden}
	}
	state := next(states, m.kindState(i), step)
	oldHide, oldKinds := m.hide, m.kinds
	m.hide[i] = state == kindHidden
	if m.speak && state != kindHidden {
		var kinds []string
		for _, k := range iff.Kinds { // keep them in this order
			if k == iff.Kinds[i] && state == kindRead || k != iff.Kinds[i] && slices.Contains(m.kinds, k) {
				kinds = append(kinds, k)
			}
		}
		m.kinds = kinds
	}
	switch {
	case len(m.Filter().Shown()) == 0:
		m.message = "At least one kind must be shown."
	case m.speak && len(m.reading()) == 0:
		m.message = `At least one kind must be read. To hear nothing, turn off "Read aloud".`
	}
	if m.message != "" {
		m.hide, m.kinds = oldHide, oldKinds
		return
	}
	m.announcer.SetFilter(m.Filter())
	m.announcer.SetKinds(m.reading())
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
	if len(m.reading()) == 0 { // they were hidden while speech was off
		m.kinds = slices.Clone(iff.Kinds)
	}
	m.announcer.SetKinds(m.reading())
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
		label, value = strings.ToUpper(kind[:1])+kind[1:], m.kindState(row-rowKinds)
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
		return []line{m.closedLine()}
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
	// The message line is always present, so that the table does not move when one appears.
	return append(lines, line{text: " Status: " + status}, menuTextLine("        "+aboutText()),
		menuTextLine(strings.Join(strings.Fields(m.message), " ")))
}

// menuTextLine cuts text to the width of the display.
func menuTextLine(text string) line {
	runes := []rune(text)
	return line{text: " " + string(runes[:min(len(runes), tableWidth-1)])}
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
