package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"cmd/go2lean/internal/translate"
)

// maxPositions is the number of positions that the text output shows for
// each function or construct. The JSON output has all of them.
const maxPositions = 5

// needsReport is the output of go2lean needs.
type needsReport struct {
	// Models are the library functions, types and variables with no model,
	// the most uses first.
	Models []need `json:"models"`
	// OtherModules are the functions, types and variables of packages of
	// other modules, which go2lean does not translate (issue #78).
	OtherModules []need `json:"otherModules"`
	// Unsupported are the constructs that go2lean does not support yet.
	Unsupported []need `json:"unsupported"`
	// SharedMemory are the unsupported constructs that share memory, by
	// the rule of docs/design/shared-memory.md that would accept them.
	SharedMemory []sharedRule `json:"sharedMemory"`
	// Other are the other translation errors (for example, in a contract).
	Other []otherError `json:"other"`
	// Packages are the packages that go2lean could not read.
	Packages []packageError `json:"packages"`
}

type need struct {
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Issue       int    `json:"issue,omitempty"`
	IssueURL    string `json:"issueURL,omitempty"`
	SearchURL   string `json:"searchURL,omitempty"`
	NewIssueURL string `json:"newIssueURL,omitempty"`
	// Rules counts the uses of a construct that shares memory by the rule
	// that would accept them.
	Rules     map[string]int `json:"rules,omitempty"`
	Positions []string       `json:"positions"`
}

// sharedRule is a rule of the design for shared memory, with the uses that
// it would accept.
type sharedRule struct {
	Rule string `json:"rule"`
	Text string `json:"text"`
	// Count is the number of uses.
	Count int `json:"count"`
	// Reasons counts the uses by the construct (the name in Unsupported).
	Reasons   []reasonCount `json:"reasons"`
	Positions []string      `json:"positions"`
}

type reasonCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type otherError struct {
	Position string `json:"position"`
	Message  string `json:"message"`
}

type packageError struct {
	Dir   string `json:"dir"`
	Error string `json:"error"`
}

// needs lists the library calls that have no model and the unsupported
// constructs in the packages in dirs. It does not stop at the first error.
// It returns false if a package could not be read.
func needs(dirs []string, opts translate.Options, asJSON bool, stdout io.Writer) bool {
	rep := needsReport{Models: []need{}, OtherModules: []need{}, Unsupported: []need{}, SharedMemory: []sharedRule{}, Other: []otherError{}, Packages: []packageError{}}
	models := map[string]*need{}
	others := map[string]*need{}
	unsupported := map[string]*need{}
	add := func(m map[string]*need, e *translate.Error, pos string) {
		n := m[e.Name]
		if n == nil {
			n = &need{Name: e.Name, Issue: e.Issue}
			m[e.Name] = n
		}
		n.Count++
		n.Positions = append(n.Positions, pos)
		if e.Rule != "" {
			if n.Rules == nil {
				n.Rules = map[string]int{}
			}
			n.Rules[e.Rule]++
		}
	}
	rules := map[string]*sharedRule{}
	reasons := map[string]map[string]int{}
	for _, dir := range dirs {
		errs, err := translate.Needs(dir, opts)
		if err != nil {
			rep.Packages = append(rep.Packages, packageError{Dir: dir, Error: err.Error()})
			if errors.Is(err, translate.ErrNewerGo) {
				// Every package would give this error.
				break
			}
			continue
		}
		for _, e := range errs {
			pos := fmt.Sprintf("%s:%d:%d", e.Pos.Filename, e.Pos.Line, e.Pos.Column)
			switch e.Kind {
			case translate.NoModel:
				add(models, e, pos)
			case translate.OtherModule:
				add(others, e, pos)
			case translate.Unsupported:
				add(unsupported, e, pos)
				if e.Rule != "" {
					r := rules[e.Rule]
					if r == nil {
						r = &sharedRule{Rule: e.Rule}
						rules[e.Rule] = r
						reasons[e.Rule] = map[string]int{}
					}
					r.Count++
					r.Positions = append(r.Positions, pos)
					reasons[e.Rule][e.Name]++
				}
			default:
				msg, _, _ := strings.Cut(e.Msg, "\n")
				rep.Other = append(rep.Other, otherError{Position: pos, Message: msg})
			}
		}
	}
	rep.Models = sortNeeds(models, true)
	rep.OtherModules = sortNeeds(others, false)
	rep.Unsupported = sortNeeds(unsupported, false)
	for _, r := range translate.Rules {
		if sr := rules[r.Key]; sr != nil {
			sr.Text = r.Text
			for name, n := range reasons[r.Key] {
				sr.Reasons = append(sr.Reasons, reasonCount{name, n})
			}
			sort.Slice(sr.Reasons, func(i, j int) bool {
				a, b := sr.Reasons[i], sr.Reasons[j]
				if a.Count != b.Count {
					return a.Count > b.Count
				}
				return a.Name < b.Name
			})
			rep.SharedMemory = append(rep.SharedMemory, *sr)
		}
	}
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		enc.Encode(rep)
	} else {
		printNeeds(stdout, rep)
	}
	return len(rep.Packages) == 0
}

// sortNeeds gives the needs with the most uses first, and fills in the
// issue links. For a library function with no issue, the links search for
// an issue and open one.
func sortNeeds(m map[string]*need, model bool) []need {
	out := []need{}
	for _, n := range m {
		if n.Issue != 0 {
			n.IssueURL = translate.IssueURL(n.Issue)
		} else if model {
			n.SearchURL = translate.SearchURL(n.Name)
			n.NewIssueURL = translate.NewIssueURL(n.Name)
		}
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// ruleList gives the counts of a need by rule, in the order of the design:
// "alias 3, move 1".
func ruleList(m map[string]int) string {
	var parts []string
	for _, r := range translate.Rules {
		if n := m[r.Key]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", r.Key, n))
		}
	}
	return strings.Join(parts, ", ")
}

// positions gives the first positions, and the number of the others.
func positions(pos []string) string {
	more := ""
	if len(pos) > maxPositions {
		more = fmt.Sprintf(" and %d more", len(pos)-maxPositions)
		pos = pos[:maxPositions]
	}
	return strings.Join(pos, ", ") + more
}

func printNeeds(w io.Writer, rep needsReport) {
	section := func(title string, ns []need) {
		calls := 0
		for _, n := range ns {
			calls += n.Count
		}
		fmt.Fprintf(w, "%s: %d, at %d places\n", title, len(ns), calls)
		for _, n := range ns {
			fmt.Fprintf(w, "\n%5d  %s\n", n.Count, n.Name)
			switch {
			case n.IssueURL != "":
				fmt.Fprintf(w, "       issue: %s\n", n.IssueURL)
			case n.SearchURL != "":
				fmt.Fprintf(w, "       no issue: search %s or open %s\n", n.SearchURL, n.NewIssueURL)
			}
			if len(n.Rules) > 0 {
				fmt.Fprintf(w, "       shared memory, by rule: %s\n", ruleList(n.Rules))
			}
			fmt.Fprintf(w, "       at: %s\n", positions(n.Positions))
		}
	}
	section("Library code with no model", rep.Models)
	if len(rep.OtherModules) > 0 {
		fmt.Fprintln(w)
		section("Code from other modules, which go2lean does not translate", rep.OtherModules)
	}
	fmt.Fprintln(w)
	section("Unsupported constructs", rep.Unsupported)
	if len(rep.SharedMemory) > 0 {
		uses := 0
		for _, r := range rep.SharedMemory {
			uses += r.Count
		}
		fmt.Fprintf(w, "\nShared memory, by the rule of docs/design/shared-memory.md that would accept the use: %d places\n", uses)
		for _, r := range rep.SharedMemory {
			fmt.Fprintf(w, "\n%5d  %s: %s\n", r.Count, r.Rule, r.Text)
			for _, c := range r.Reasons {
				fmt.Fprintf(w, "%11d  %s\n", c.Count, c.Name)
			}
			fmt.Fprintf(w, "       at: %s\n", positions(r.Positions))
		}
	}
	if len(rep.Other) > 0 {
		fmt.Fprintf(w, "\nOther errors: %d\n\n", len(rep.Other))
		for _, o := range rep.Other {
			fmt.Fprintf(w, "%s: %s\n", o.Position, o.Message)
		}
	}
	if len(rep.Packages) > 0 {
		fmt.Fprintf(w, "\nPackages that go2lean could not read: %d\n\n", len(rep.Packages))
		for _, p := range rep.Packages {
			fmt.Fprintf(w, "%s: %s\n", p.Dir, p.Error)
		}
	}
}
