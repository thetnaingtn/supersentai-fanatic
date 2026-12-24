package zokaj

import (
	"golang.org/x/net/html"
	"testing"
)

func TestSeriesUsesEpisodeGuideTitlesWithoutChangingAvailableEpisodes(t *testing.T) {
	doc := document(t, `<h1>Sentai Team</h1>
 <table><tr><th>List Episodes</th><th>Release Date</th><th>Name</th></tr>
 <tr><td><a href="#watch">Sentai Team Episode 01</a></td><td>2026-01-01</td><td>"Ep. 1: A Hero &amp; a Friend!"<br>(Alternate language title)</td></tr>
 <tr><td><a href="?ep=2">Sentai Team Episode 02</a></td><td>2026-01-08</td><td>“Episode 02: The <strong>Second</strong> Adventure” (Translation)</td></tr>
 <tr><td>Sentai Team Episode 03</td><td>2026-01-15</td><td>Episode 03</td></tr>
 <tr><td><a href="/other.html?ep=4">Other Team Episode 04</a></td><td>2026-01-22</td><td>Wrong Team Title</td></tr>
 <tr><td><a href="#watch">Sentai Team Episode 05</a></td><td>Future</td><td>Not Available Yet</td></tr>
 <tr><td><a href="#watch">Sentai Team Episode 49</a></td><td>Final</td><td>"Final Ep.: Our Last Adventure!"<br>(Translation)</td></tr></table>
 <button>49</button><button>04</button><button>03</button><button>02</button><button>01</button>`)
	series, err := parseSeries(doc, BaseURL+"/team.html")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Episode 01 (A Hero & a Friend!)", "Episode 02 (The Second Adventure)", "Episode 03", "Episode 04", "Episode 49 (Our Last Adventure!)"}
	if len(series.Episodes) != len(want) {
		t.Fatalf("guide invented an available episode: %+v", series.Episodes)
	}
	for i, title := range want {
		if series.Episodes[i].Title != title {
			t.Errorf("episode %d: got %q want %q", i, series.Episodes[i].Title, title)
		}
	}
}

func TestGuideTitlePreservesUnprefixedNames(t *testing.T) {
	for _, test := range []struct{ body, want string }{
		{`<td>We’re Back!</td>`, "We’re Back!"},
		{`<td>"Ep. 7: A Hero's Return" (Translation)</td>`, "A Hero's Return"},
		{`<td>Episode 08 - The New Team</td>`, "The New Team"},
		{`<td>"Ep. 9: The "Great" Return"<br>(Translation)</td>`, `The "Great" Return`},
		{`<td></td>`, ""},
	} {
		doc := document(t, "<table><tr>"+test.body+"</tr></table>")
		var got string
		walk(doc, func(n *html.Node) {
			if n.Data == "td" {
				got = guideEpisodeTitle(n)
			}
		})
		if got != test.want {
			t.Errorf("%s: got %q want %q", test.body, got, test.want)
		}
	}
}
