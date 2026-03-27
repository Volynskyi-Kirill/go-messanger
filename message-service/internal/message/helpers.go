package message

func normalizeTimeQuery(timeStr string) string {
	t := timeStr

	if len(t) >= 6 && t[len(t)-6] == ' ' {
		t = t[:len(t)-6] + "+" + t[len(t)-5:]
	}

	return t
}
