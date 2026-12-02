package tui

import "github.com/lfeagan/claude-sitrep/internal/i18n"

// verbText is the name of an action as a message says it: "remove: the queue is empty". The code that decides anything uses the English
// verb, which is an identifier; only what a person reads comes from the catalog.
func verbText(verb string) string {
	switch verb {
	case "take", "remove", "alias", "move", "pin", "unpin", "add", "edit", "queue", "copy", "snooze", "prune", "jump", "branch":
		return i18n.T("verb." + verb)
	}
	return verb
}

// refusal is the one form of a message that says an action did not happen: the action, then why.
func refusal(verb, why string) string {
	return i18n.T("msg.refuse", "verb", verbText(verb), "why", why)
}

// whyText is a reason, from the catalog.
func whyText(key string, kv ...any) string { return i18n.T("why."+key, kv...) }

// sayText is a message that is not a refusal, from the catalog.
func sayText(key string, kv ...any) string { return i18n.T("say."+key, kv...) }
