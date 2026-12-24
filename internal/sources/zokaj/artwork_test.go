package zokaj

import (
	"context"
	"testing"
)

func TestCoverUsesPublishedMetadataAndSafeFallbacks(t *testing.T) {
	for _, test := range []struct{ name, body, want string }{
		{"open graph", `<meta property="og:image" content="/covers/team.jpg"><meta name="twitter:image" content="/covers/other.jpg"><img alt="Team" src="/covers/fallback.jpg">`, BaseURL + "/covers/team.jpg"},
		{"twitter", `<meta name="twitter:image" content="https://images.example.com/team.webp">`, "https://images.example.com/team.webp"},
		{"featured image", `<img class="attachment-large wp-post-image" data-src="/covers/team.webp" src="data:image/png;base64,placeholder">`, BaseURL + "/covers/team.webp"},
		{"matching alt", `<img alt="Logo" src="/logo.png"><img alt="Team" src="/covers/team.png">`, BaseURL + "/covers/team.png"},
		{"unsafe metadata fallback", `<meta property="og:image" content="http://127.0.0.1/private"><img alt="Team" src="/covers/team.jpg">`, BaseURL + "/covers/team.jpg"},
		{"no arbitrary first image", `<img alt="Admin avatar" src="/avatar.png">`, ""},
		{"no image", `<h1>Team</h1>`, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := parseCover(document(t, test.body), BaseURL+"/team.html", "Team")
			if got != test.want {
				t.Fatalf("got %q want %q", got, test.want)
			}
		})
	}
	for _, raw := range []string{"javascript:alert(1)", "file:///private/a.png", "https://127.0.0.1/a.png", "https://192.168.0.1/a.png", "https://localhost/a.png", "https://user:pass@cdn.example.com/a.png"} {
		if got := imageURL(BaseURL, raw); got != "" {
			t.Errorf("unsafe image accepted: %q", got)
		}
	}
}

func TestSeriesAndArtworkExposeCoverWithoutDownloadingIt(t *testing.T) {
	body := `<h1>Team</h1><meta property="og:image" content="/covers/team.jpg"><button>01</button>`
	series, err := parseSeries(document(t, body), BaseURL+"/team.html")
	if err != nil || series.CoverURL != BaseURL+"/covers/team.jpg" {
		t.Fatalf("series cover: %+v %v", series, err)
	}
	cover, err := clientWith(body, 200).Artwork(context.Background(), BaseURL+"/team.html")
	if err != nil || cover != series.CoverURL {
		t.Fatalf("artwork lookup: %q %v", cover, err)
	}
}
