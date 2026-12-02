// Package render draws the plain text listing that `sitrep ls` prints, from a snapshot: an Inbox, then a table of sessions with their
// Objective, Progress and Now, and optionally their queues. The text is the bash one (render_frame in bin/sitrep), without its height
// limit, wrapping and highlight, which belonged to the retired watch loop.
package render

import (
	"fmt"
	"strings"

	"github.com/lfeagan/claude-sitrep/internal/snapshot"
	"github.com/lfeagan/claude-sitrep/internal/state"
	"github.com/lfeagan/claude-sitrep/internal/textsafe"
)

// Opts say how to draw.
type Opts struct {
	Verbose bool // add the Progress line, and list each queue when Items is above 0
	Items   int  // how many queue items to list
	Cols    int  // the width the Inbox and queue lines are cut to
}

// List says whether queues are listed, not just summarized.
func (o Opts) List() bool { return o.Verbose && o.Items > 0 }

// Cap is how many items of each queue the snapshot has to hold for these options.
func (o Opts) Cap() int {
	if o.List() {
		return o.Items
	}
	return 1 // the next item
}

// MaxLabelWidth is the widest the first column grows: a name of at most 12 columns, a space and the short id in parentheses.
const MaxLabelWidth = 19

// idLabel is what the first column holds: the short id, or, for a session with a name, the name (cut with an ellipsis) and the short id, so
// that the id is never hidden by the name.
func idLabel(s snapshot.Session) string {
	if s.Alias == "" {
		return s.Short
	}
	return textsafe.Fit(text(s.Alias), 12).String() + " (" + s.Short + ")"
}

// branchMark leads the label of a Branch listed under its parent, indented by how deep it is.
func branchMark(depth int) string {
	if depth == 0 {
		return ""
	}
	return strings.Repeat("  ", depth-1) + "└ "
}

// idCell is a session's label cut to the column and padded to its width.
func idCell(label string, w int) string {
	return pad(textsafe.Fit(text(label), w), w)
}

// pad pads t with spaces to n columns.
func pad(t textsafe.Text, n int) string {
	return t.String() + strings.Repeat(" ", max(0, n-textsafe.Width(t)))
}

func text(s string) textsafe.Text { return textsafe.Clean(s, 0) }

// summary is "empty", "1 item" or "N items", and the next item unless only the count is wanted.
func summary(q snapshot.Queue, countOnly bool) string {
	var s string
	switch q.Count {
	case 0:
		s = "empty"
	case 1:
		s = "1 item"
	default:
		s = fmt.Sprintf("%d items", q.Count)
	}
	if q.Count > 0 && !countOnly && len(q.Items) > 0 {
		s += ", next: " + q.Items[0].String()
	}
	return s
}

// list is the first max items, numbered, then "+K more". The first line has the prefix first, the rest have other.
func list(q snapshot.Queue, max int, first, other string) []string {
	var out []string
	for i, it := range q.Items {
		if i >= max {
			break
		}
		p := other
		if i == 0 {
			p = first
		}
		out = append(out, fmt.Sprintf("%s%d. %s", p, i+1, it))
	}
	if q.Count > max {
		out = append(out, fmt.Sprintf("%s+%d more", other, q.Count-max))
	}
	return out
}

func fit(s string, cols int) string { return textsafe.Fit(text(s), cols).String() }

// stateCell is the state as the listing draws it: a ● leads the state of a session that needs the user, and a hollow ○ one that was
// snoozed, as in the dashboard, so that waiting for you can be told from waiting for nothing in plain text.
func stateCell(s snapshot.Session) textsafe.Text {
	switch {
	case s.NeedsInput:
		return text("● " + s.StateLabel)
	case s.Snoozed:
		return text("○ " + s.StateLabel)
	}
	return text(s.StateLabel)
}

// Frame draws the listing, one string per line. It is empty when there is nothing to show.
func Frame(snap snapshot.Snapshot, o Opts) []string {
	order, depth := snapshot.Tree(len(snap.Sessions), func(i int) string { return string(snap.Sessions[i].ID) }, func(i int) string { return string(snap.Sessions[i].Parent) })
	listed := map[string]snapshot.Session{}
	dirW, stateW, idW := 9, 5, 4
	for k, i := range order {
		s := snap.Sessions[i]
		listed[string(s.ID)] = s
		idW = min(max(idW, textsafe.Width(text(branchMark(depth[k])+idLabel(s)))), MaxLabelWidth+2*depth[k])
		stateW = max(stateW, textsafe.Width(stateCell(s)))
		dirW = max(dirW, textsafe.Width(s.Dir))
	}
	var out []string
	if snap.Inbox.Count > 0 {
		if o.List() {
			out = append(out, fit("Inbox: "+summary(snap.Inbox, true), o.Cols))
			for _, l := range list(snap.Inbox, o.Items, "    ", "    ") {
				out = append(out, fit(l, o.Cols))
			}
		} else {
			out = append(out, fit("Inbox: "+summary(snap.Inbox, false), o.Cols))
		}
	}
	if len(snap.Sessions) > 0 {
		out = append(out, fmt.Sprintf("%s  %s  %s  %s", idCell("ID", idW), pad(text("DIRECTORY"), dirW), pad(text("STATE"), stateW), "QUEUE"))
	}
	avail := max(10, o.Cols-idW-dirW-stateW-6)
	for k, i := range order {
		s := snap.Sessions[i]
		out = append(out, fmt.Sprintf("%s  %s  %s  %s", idCell(branchMark(depth[k])+idLabel(s), idW), pad(s.Dir, dirW), pad(stateCell(s), stateW), fit(summary(s.Queue, o.List()), avail)))
		if s.Parent != "" && depth[k] == 0 { // a parent that is listed has its Branches under it
			out = append(out, "    Branch of: "+parentLabel(s.Parent, listed))
		}
		out = append(out, "    Objective: "+s.Objective.String())
		if o.Verbose {
			out = append(out, "    Progress:  "+s.Progress.String())
		}
		out = append(out, "    Now:       "+s.Now.String())
		if o.Verbose && s.AgentName != nil && s.Running {
			out = append(out, "    Message:   "+s.AgentName.String()+" (its name for SendMessage)")
		}
		if o.List() {
			for _, l := range list(s.Queue, o.Items, "    Queue:     ", "               ") {
				out = append(out, fit(l, o.Cols)) // as the inbox's: a long item, such as a report, is one line here
			}
		}
	}
	if snap.Hidden.Ended > 0 {
		out = append(out, fmt.Sprintf("+%d ended (--all)", snap.Hidden.Ended))
	}
	if snap.Hidden.StrandedItems > 0 {
		out = append(out, fmt.Sprintf("%d items stranded in ended sessions (sitrep prune)", snap.Hidden.StrandedItems))
	}
	return out
}

// parentLabel names the parent of a Branch that is not listed under it: by its label when it is listed elsewhere, else by its short id.
func parentLabel(id state.ID, listed map[string]snapshot.Session) string {
	if p, ok := listed[string(id)]; ok {
		return idLabel(p)
	}
	return string(id[:min(len(id), 4)])
}
