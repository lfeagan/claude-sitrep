package tui

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// foldText is s as the filter compares it: in compatibility form and case-folded, so that a decomposed accent, a fullwidth letter and a
// capital all match their plain forms. It is for comparing only, never shown or stored, since it turns a fullwidth solidus into "/" and a
// circled digit into a plain one. The language is fixed (a new Caser each time, as one is not safe for concurrent use, and never set from the
// locale), so "ß" is not "ss" and the answer does not depend on the machine.
func foldText(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return strings.ToLower(s)
	}
	return norm.NFKC.String(cases.Fold().String(norm.NFKC.String(s)))
}
