package report

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Allan-Nava/latencyprobe/internal/finding"
)

func TestSummaryIsTheVerdictWorstFirst(t *testing.T) {
	r := &finding.Result{Source: "https://o/master.m3u8", Playlist: "https://o/720p.m3u8", Requests: 12, Findings: []finding.Finding{
		{Check: "delta", Status: finding.OK, Message: "fine"},
		{Check: "blocking", Rule: "§6.2.5.2", Status: finding.BAD, Message: "the reload did not block"},
		{Check: "report", Status: finding.WARN, Message: "no rendition report"},
	}}
	r.Sort()
	b, err := Summary(r, "v9", SummaryLimit)
	if err != nil {
		t.Fatal(err)
	}
	var s SummaryReport
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, b)
	}
	if s.Tool != "latencyprobe" || s.Version != "v9" || s.Source != r.Source || s.Worst != finding.BAD {
		t.Errorf("header %+v", s)
	}
	if s.Counts[finding.OK] != 1 || len(s.Problems) != 2 || s.Problems[0].Check != "blocking" || s.Problems[0].Rule != "§6.2.5.2" {
		t.Errorf("counts %v, problems %+v", s.Counts, s.Problems)
	}
	if s.Problems[0].Target != r.Playlist {
		t.Errorf("a problem names the media playlist it is about: %q", s.Problems[0].Target)
	}
}

func TestSummaryFitsAndCountsWhatItLeftOut(t *testing.T) {
	r := &finding.Result{Source: "u"}
	for range 100 {
		r.Findings = append(r.Findings, finding.Finding{Check: "latency", Status: finding.WARN, Message: strings.Repeat("é", 400)})
	}
	b, err := Summary(r, "v1", SummaryLimit)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > SummaryLimit {
		t.Fatalf("%d bytes", len(b))
	}
	var s SummaryReport
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if s.Omitted == 0 || len(s.Problems)+s.Omitted != 100 {
		t.Errorf("shown %d + omitted %d", len(s.Problems), s.Omitted)
	}
	if m := s.Problems[0].Message; !utf8.ValidString(m) || len(m) > summaryMessageMax || !strings.HasSuffix(m, "…") {
		t.Errorf("message %q", m)
	}
	if _, err := Summary(&finding.Result{Source: strings.Repeat("x", 200)}, "v1", 64); err == nil {
		t.Error("a summary that cannot fit is an error")
	}
}
