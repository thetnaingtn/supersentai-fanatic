package fandom

import (
	"strings"
	"testing"
)

func TestEpisodeSummaryAllowsSpoilersAndPrefersSynopsis(t *testing.T) {
	body := `== Plot ==
A lengthy battle takes place.
== Synopsis ==
The [[Team|heroes]] discover the villain's identity and finally defeat their enemy.<ref>Reference</ref>

A friend returns.
== Cast ==
Cast information.`
	got := episodeSummary(body)
	want := "The heroes discover the villain's identity and finally defeat their enemy.\n\nA friend returns."
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	for _, label := range []string{"Summary", "Plot", "Spoiler-free summary"} {
		if got := episodeSummary("== " + label + " ==\nA hero dies in the final battle."); got != "A hero dies in the final battle." {
			t.Errorf("%s was unexpectedly filtered: %q", label, got)
		}
	}
}
func TestSummaryCleansMarkupAndSkipsOtherSections(t *testing.T) {
	body := `== Synopsis ==
{{Unneeded|{{Nested|template}}}} The '''team''' meets [[Hero|a hero]]. [[File:Image.png|thumb|[[Hero]]]] <script>bad()</script><ref>citation</ref> They visit [https://example.com a village] &amp; return.
== Music ==
This is not part of the summary.`
	got := episodeSummary(body)
	if got != "The team meets a hero. They visit a village & return." {
		t.Fatalf("markup not cleaned: %q", got)
	}
	if got := episodeSummary("An introductory paragraph.\n== Cast ==\nActors."); got != "" {
		t.Fatal("unrelated text used as summary")
	}
	if got := episodeSummary("<!--\n== Synopsis ==\nHidden content.\n-->\n== Plot ==\nAn adventure."); got != "An adventure." {
		t.Fatal("comment treated as synopsis")
	}
}
func TestSummaryLengthAndSubsections(t *testing.T) {
	if got := episodeSummary("== Plot ==\nAn adventure.\n=== Later ===\nA final battle.\n== Cast ==\nNames."); got != "An adventure.\n\nA final battle." {
		t.Fatalf("bad subsection text: %q", got)
	}
	got := episodeSummary("== Synopsis ==\n" + strings.Repeat("word ", 181))
	if len(strings.Fields(got)) > 180 || !strings.HasSuffix(got, "…") {
		t.Fatal("summary length was not bounded")
	}
}
