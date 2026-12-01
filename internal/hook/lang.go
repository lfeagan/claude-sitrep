package hook

import (
	"strings"

	"golang.org/x/text/language"
)

// keepKeys is said with every language: field() reads the three lines by their English keys, so a summary whose keys were translated is
// dropped without a word.
const keepKeys = "Keep the words Objective, Progress and Now as written."

// languageSentence is the sentence of the summarizer's prompt that says what language the three lines are written in: the one of the
// user's messages, or the one the user chose. The chosen one goes into a prompt, so it is parsed, and only the canonical tag that comes back
// is used, inside a fixed sentence. A name such as "English", a long string, or anything that does not parse is ignored, as is "und".
func languageSentence(chosen string) string {
	if tag, ok := parseLanguage(chosen); ok {
		return "Write the three lines in the language with the tag " + tag + ". " + keepKeys
	}
	return "Write the three lines in the language of the user's messages in the transcript. " + keepKeys
}

// parseLanguage is the canonical form of a language tag (en, ja, zh-Hans, pt-BR), and whether s was one.
func parseLanguage(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 35 {
		return "", false
	}
	t, err := language.Parse(s)
	if err != nil || t == language.Und {
		return "", false
	}
	return t.String(), true
}
