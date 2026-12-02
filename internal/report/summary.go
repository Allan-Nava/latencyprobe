package report

import (
	"encoding/json"
	"fmt"

	"github.com/Allan-Nava/latencyprobe/internal/finding"
)

// SummaryLimit is the size --summary-file stays under: 4096 bytes, what Kubernetes keeps of a
// container's termination message. In a Pod, `--summary-file /dev/termination-log` hands the
// verdict to whatever reads the Pod's status — streamprobe-operator does — with no log access
// for the reader and no API write for the Pod. The shape is segcheck's --summary-file, so one
// reader serves both tools.
const SummaryLimit = 4096

// summaryMessageMax caps one problem's message, so a single long one cannot push the rest out.
const summaryMessageMax = 200

// SummaryReport is what --summary-file writes: the verdict of a run, small enough for a
// termination message. The full detail stays in --format json.
type SummaryReport struct {
	Tool     string                 `json:"tool"`
	Version  string                 `json:"version"`
	Source   string                 `json:"source"`
	Worst    finding.Status         `json:"worst"`
	Counts   map[finding.Status]int `json:"counts"`
	Requests int                    `json:"requests"`
	// Problems are the findings above OK, worst first, as many as fit.
	Problems []SummaryProblem `json:"problems"`
	// Omitted counts the problems that did not fit, so a cut list never reads as the whole.
	Omitted int `json:"omitted,omitempty"`
}

// SummaryProblem is one finding above OK. Target is the media playlist the probe followed.
type SummaryProblem struct {
	Check   string         `json:"check"`
	Rule    string         `json:"rule,omitempty"`
	Target  string         `json:"target"`
	Status  finding.Status `json:"status"`
	Message string         `json:"message"`
}

// Summary renders r as a SummaryReport of at most limit bytes, dropping problems from the end
// (r is sorted worst first) until it fits.
func Summary(r *finding.Result, version string, limit int) ([]byte, error) {
	target := r.Playlist
	if target == "" {
		target = r.Source
	}
	s := SummaryReport{
		Tool: "latencyprobe", Version: version, Source: r.Source,
		Worst: r.Worst(), Counts: r.Count(), Requests: r.Requests, Problems: []SummaryProblem{},
	}
	for _, f := range r.Findings {
		if f.Status == finding.OK {
			continue
		}
		msg := f.Message
		if len(msg) > summaryMessageMax {
			msg = truncateUTF8(msg, summaryMessageMax-len("…")) + "…"
		}
		s.Problems = append(s.Problems, SummaryProblem{Check: f.Check, Rule: f.Rule, Target: target, Status: f.Status, Message: msg})
	}
	total := len(s.Problems)
	for {
		s.Omitted = total - len(s.Problems)
		// Marshal cannot fail here: strings, ints and a map with string keys.
		b, _ := json.Marshal(s)
		if len(b) <= limit {
			return b, nil
		}
		if len(s.Problems) == 0 {
			return nil, fmt.Errorf("the summary is %d bytes without any problem listed, over the %d limit", len(b), limit)
		}
		s.Problems = s.Problems[:len(s.Problems)-1]
	}
}

// truncateUTF8 cuts s, longer than n bytes, to at most n without splitting a character.
func truncateUTF8(s string, n int) string {
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}
