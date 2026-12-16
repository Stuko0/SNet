package views

import (
	"github.com/Stuko0/SNet/internal/i18n"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
)

type sortMode int

const (
	sortNatural sortMode = iota
	sortName
	sortType
	sortStatus
)

func (o sortMode) String() string {
	switch o {
	case sortName:
		return i18n.T("name")
	case sortType:
		return i18n.T("type")
	case sortStatus:
		return i18n.T("status")
	default:
		return i18n.T("natural")
	}
}

func (o sortMode) next() sortMode {
	return (o + 1) % 4
}

type listFilter struct {
	active bool
	input  textinput.Model
}

func newFilter(placeholder string) listFilter {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.CharLimit = 64
	ti.Width = 30
	return listFilter{input: ti}
}

func (f *listFilter) open() {
	f.active = true
	f.input.Focus()
}

func (f *listFilter) close() {
	f.active = false
	f.input.SetValue("")
	f.input.Blur()
}

func (f listFilter) Value() string { return f.input.Value() }

func (f listFilter) query() string {
	return strings.ToLower(strings.TrimSpace(f.input.Value()))
}

func (f listFilter) isEmpty() bool { return f.query() == "" }

func (f listFilter) matches(campos ...string) bool {
	q := f.query()
	if q == "" {
		return true
	}
	for _, c := range campos {
		if strings.Contains(strings.ToLower(c), q) {
			return true
		}
	}
	return false
}

type entryKey[T any] struct {
	item   T
	fields []string
}

func filterAndSort[T any](
	items []T,
	f listFilter,
	sortMode sortMode,
	campos func(T) []string,
	comparar func(a, b T, sortMode sortMode) bool,
) []T {
	q := strings.ToLower(strings.TrimSpace(f.input.Value()))

	out := make([]entryKey[T], 0, len(items))
	for _, it := range items {
		raw := campos(it)
		norm := make([]string, len(raw))
		match := q == ""
		for i, c := range raw {
			norm[i] = strings.ToLower(c)
			if q != "" && !match && strings.Contains(norm[i], q) {
				match = true
			}
		}
		if q != "" && !match {
			continue
		}
		out = append(out, entryKey[T]{item: it, fields: norm})
	}

	if sortMode != sortNatural && comparar != nil {
		sort.SliceStable(out, func(i, j int) bool {
			return comparar(out[i].item, out[j].item, sortMode)
		})
	}

	result := make([]T, 0, len(out))
	for _, e := range out {
		result = append(result, e.item)
	}
	return result
}

func filterIndicator(f listFilter, mostrados, total int) string {
	if f.isEmpty() {
		return ""
	}
	return " · " + itoa(mostrados) + "/" + itoa(total) + " coinciden"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
