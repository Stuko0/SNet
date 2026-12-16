package network

import "strings"

func splitTerse(line string) []string {
	var (
		parts []string
		cur   strings.Builder
	)
	escaped := false
	for _, r := range line {
		switch {
		case escaped:

			if r != ':' && r != '\\' {
				cur.WriteRune('\\')
			}
			cur.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == ':':
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}

	if escaped {
		cur.WriteRune('\\')
	}
	parts = append(parts, cur.String())
	return parts
}

func splitTerseN(line string, n int) []string {
	if n <= 1 {
		return []string{line}
	}
	all := splitTerse(line)
	if len(all) <= n {
		return all
	}
	out := make([]string, 0, n)
	out = append(out, all[:n-1]...)
	out = append(out, strings.Join(all[n-1:], ":"))
	return out
}
