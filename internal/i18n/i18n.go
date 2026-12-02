// Package i18n gives the words that a person reads on a screen. English is the source and the fallback: a key that the chosen language
// lacks gives the English text, and a key that English lacks gives the key, so a missing translation is never an empty screen.
//
// A catalog is an embedded JSON file. It is cleaned when it is loaded (textsafe.Strip), so that it cannot bring a control, format or bidi
// character, or an escape, to a screen, whatever it holds. Only the dashboard and the commands that print for a person load one: a hook
// never does, and the machine formats (ls --json, the state files, the commands and their flags) are not translated.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

//go:embed lang/*.json
var files embed.FS

// Shipped are the languages that have a catalog, by the tag of its file. English (American) is first, and is the source.
var Shipped = []string{"de", "en", "en-GB", "es", "fr", "ja", "ko", "pt-BR", "ru", "uk", "zh-Hans"}

// Overlay says whether a language is a regional form of English: its catalog holds only the texts that differ (spelling), and the rest
// comes from English.
func Overlay(tag string) bool { return tag == "en-GB" }

// A message is one text, or one text for each plural category of the language: zero, one, two, few, many and other. "other" is always there.
type message map[string]string

type catalog map[string]message

var (
	mu          sync.RWMutex
	english     catalog // loaded when the first text is asked for, so that a hook, which never asks, never parses a catalog
	englishOnce sync.Once
	current     catalog // nil is English
	lang        = "en"
)

// eng is the English catalog, loaded once.
func eng() catalog {
	englishOnce.Do(func() { english = mustLoad("en") })
	return english
}

// load reads the catalog of a shipped language.
func load(tag string) (c catalog, err error) {
	defer func() {
		if r := recover(); r != nil {
			c, err = nil, fmt.Errorf("catalog %s: %v", tag, r)
		}
	}()
	ok := false
	for _, s := range Shipped {
		ok = ok || s == tag
	}
	if !ok {
		return nil, fmt.Errorf("no catalog for %q", tag)
	}
	data, err := files.ReadFile("lang/" + tag + ".json")
	if err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("catalog %s: %w", tag, err)
	}
	c = catalog{}
	for k, v := range raw {
		var one string
		var forms map[string]string
		m := message{}
		switch {
		case json.Unmarshal(v, &one) == nil:
			m["other"] = textsafe.Strip(one).String()
		case json.Unmarshal(v, &forms) == nil && forms["other"] != "":
			for cat, text := range forms {
				m[cat] = textsafe.Strip(text).String()
			}
		default:
			return nil, fmt.Errorf("catalog %s: the message %q is neither a text nor texts with an \"other\"", tag, k)
		}
		c[k] = m
	}
	return c, nil
}

// mustLoad is load for English, which the tests parse: if it ever fails at run time, every key is its own text.
func mustLoad(tag string) catalog {
	c, err := load(tag)
	if err != nil {
		return catalog{}
	}
	return c
}

// Use chooses the language of T and N: a shipped tag, or English for anything else, or when its catalog cannot be read.
func Use(tag string) {
	c, err := load(tag)
	mu.Lock()
	defer mu.Unlock()
	if err != nil || tag == "en" {
		current, lang = nil, "en"
		return
	}
	current, lang = c, tag
}

// Language is the tag in use.
func Language() string {
	mu.RLock()
	defer mu.RUnlock()
	return lang
}

// Choose is the shipped language that the environment asks for: SITREP_LANG, else LC_ALL, LC_MESSAGES and LANG, the first that is set. Only
// the language part counts (ja_JP.UTF-8 is ja), and it is looked up in the list of what is shipped: the value is never part of a file name.
// C, POSIX, an unknown language, Traditional Chinese and Portuguese outside Brazil (no catalog yet) give English.
func Choose(get func(string) string) string {
	for _, name := range []string{"SITREP_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(get(name)); v != "" {
			return fromLocale(v)
		}
	}
	return "en"
}

func fromLocale(v string) string {
	if len(v) > 64 {
		return "en"
	}
	if i := strings.IndexAny(v, ".@"); i >= 0 {
		v = v[:i]
	}
	parts := strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) == 0 {
		return "en"
	}
	switch parts[0] {
	case "en":
		for _, p := range parts[1:] {
			if p == "gb" || p == "au" || p == "nz" || p == "ie" { // the countries that spell with our, ise and gray
				return "en-GB"
			}
		}
		return "en"
	case "de", "es", "fr", "ja", "ko", "ru", "uk": // be is a language of its own, and English until it has a catalog
		return parts[0]
	case "pt":
		for _, p := range parts[1:] {
			if p == "br" { // Portugal and the other countries write their own Portuguese, which has no catalog yet
				return "pt-BR"
			}
		}
		return "en"
	case "zh":
		for _, p := range parts[1:] {
			if p == "hant" || p == "tw" || p == "hk" || p == "mo" { // Traditional Chinese has no catalog yet
				return "en"
			}
		}
		return "zh-Hans"
	}
	return "en"
}

// T is the text of a key, with {name} placeholders filled from the pairs after it: T("cluster.inbox", "n", 3). A placeholder is replaced in
// one pass over the template, so that a value that holds {another} is not expanded again, and a name that has no value stays as it is.
func T(key string, kv ...any) string {
	return fill(find(key, -1), kv)
}

// N is T for a message that depends on a count: the text for the plural category of n in the language in use, with {n} set to n.
func N(key string, n int, kv ...any) string {
	return fill(find(key, n), append([]any{"n", n}, kv...))
}

// find looks up a key in the language in use, then in English. For a count (n of 0 or more) the text is the one for the plural category
// of n in the language of the catalog it is found in, so that English text found as a fallback still has its own one and other.
func find(key string, n int) string {
	mu.RLock()
	cur, tag := current, lang
	mu.RUnlock()
	if cur == nil {
		cur = eng()
	}
	for _, c := range []struct {
		cat catalog
		tag string
	}{{cur, tag}, {eng(), "en"}} {
		if m, ok := c.cat[key]; ok {
			if n >= 0 {
				if t, ok := m[category(c.tag, n)]; ok {
					return t
				}
			}
			if t, ok := m["other"]; ok {
				return t
			}
		}
	}
	return key
}

// category is the plural category of n in a language: English, in any region, German, Spanish and Brazilian Portuguese have one and other, French counts 0 as one
// too, Russian and Ukrainian have one (1, 21, 31), few (2-4, 22-24) and many (0, 5-20, 25-30), and Chinese, Japanese and Korean have only other.
func category(tag string, n int) string {
	if tag == "ru" || tag == "uk" {
		switch d, dd := n%10, n%100; {
		case d == 1 && dd != 11:
			return "one"
		case d >= 2 && d <= 4 && (dd < 12 || dd > 14):
			return "few"
		default:
			return "many"
		}
	}
	switch {
	case (tag == "en" || strings.HasPrefix(tag, "en-") || tag == "de" || tag == "es" || tag == "pt-BR") && n == 1:
		return "one"
	case tag == "fr" && (n == 0 || n == 1):
		return "one"
	}
	return "other"
}

func fill(template string, kv []any) string {
	if !strings.Contains(template, "{") {
		return template
	}
	vals := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		if name, ok := kv[i].(string); ok {
			vals[name] = fmt.Sprint(kv[i+1])
		}
	}
	var b strings.Builder
	for i := 0; i < len(template); {
		if template[i] == '{' {
			if j := strings.IndexByte(template[i:], '}'); j > 0 {
				if v, ok := vals[template[i+1:i+j]]; ok {
					b.WriteString(v)
					i += j + 1
					continue
				}
			}
		}
		b.WriteByte(template[i])
		i++
	}
	return b.String()
}
