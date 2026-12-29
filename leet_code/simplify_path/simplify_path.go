package simplify_path

import "strings"

func SimplifyPath(path string) string {
	stack := make([]string, 0, 8)

	for i := 0; i < len(path); {
		// Skip consecutive slashes.
		for i < len(path) && path[i] == '/' {
			i++
		}
		start := i
		for i < len(path) && path[i] != '/' {
			i++
		}
		part := path[start:i]

		switch part {
		case "", ".":
			// No-op.
		case "..":
			if n := len(stack); n > 0 {
				stack = stack[:n-1]
			}
		default:
			stack = append(stack, part)
		}
	}

	if len(stack) == 0 {
		return "/"
	}

	var b strings.Builder
	// Estimate capacity: sum of parts + one '/' per part.
	totalLen := len(stack)
	for _, part := range stack {
		totalLen += len(part)
	}
	b.Grow(totalLen)

	for _, part := range stack {
		b.WriteByte('/')
		b.WriteString(part)
	}
	return b.String()
}
