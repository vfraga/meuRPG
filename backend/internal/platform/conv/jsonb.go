package conv

// JSONBTextLen is the length of the text form of compact JSON that the database checks:
// JSONB writes ": " and ", " where compact JSON writes ":" and ",", one byte more for
// each one outside a string.
func JSONBTextLen(compact []byte) int {
	n, inString, escaped := len(compact), false, false
	for _, b := range compact {
		switch {
		case escaped:
			escaped = false
		case inString && b == '\\':
			escaped = true
		case b == '"':
			inString = !inString
		case !inString && (b == ',' || b == ':'):
			n++
		}
	}
	return n
}
