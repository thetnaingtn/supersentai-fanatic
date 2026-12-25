package zokaj

import "testing"

func TestReleaseYearUsesLabelledPremiereMetadata(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       int
	}{
		{"series run", `<h1>Team 2000</h1><table><tr><th>Original release</th><td>February 18, 1993 – February 11, 1994</td></tr></table>`, 1993},
		{"movie", `<table><tr><td>Release date:</td><td>July 22, 2022</td></tr></table>`, 2022},
		{"unrelated years", `<h1>Team 2000</h1><table><tr><td>Episode</td><td>2024</td></tr></table><footer>2026</footer>`, 0},
		{"unknown", `<table><tr><th>Original release</th><td>TBA</td></tr></table>`, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := parseReleaseYear(document(t, test.body)); got != test.want {
				t.Fatalf("got %d, want %d", got, test.want)
			}
		})
	}
}

func TestSeriesCarriesReleaseYear(t *testing.T) {
	source, err := parseSeries(document(t, `<h1>Team</h1><button>1</button><table><tr><td>Original release</td><td>March 2, 2025</td></tr></table>`), "https://zokaj.com/team.html")
	if err != nil || source.ReleaseYear != 2025 {
		t.Fatalf("release metadata: %+v, %v", source, err)
	}
}
