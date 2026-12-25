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

func TestCatalogPairsEachTitleWithItsOwnThumbnail(t *testing.T) {
	doc := document(t, `<main>
 <article><a href="/team-a.html"><img src="/covers/a.jpg"></a><h2><a href="/team-a.html">Team A</a></h2></article>
 <article><a href="/team-b.html"><img src="data:image/png;base64,placeholder" data-src="/covers/b.webp"></a><h2><a href="/team-b.html">Team B</a></h2></article>
 <article><img alt="Team C" src="/covers/c.png"><h2><a href="/team-c.html">Team C</a></h2></article>
 <article><h2><a href="/team-d.html">Team D</a></h2></article>
 <a rel="next" href="/super-sentai/page/2">Next</a></main>`)
	result := parseCatalog(doc, BaseURL+"/super-sentai")
	if len(result.Titles) != 4 {
		t.Fatalf("wrong titles: %+v", result)
	}
	for i, want := range []string{BaseURL + "/covers/a.jpg", BaseURL + "/covers/b.webp", BaseURL + "/covers/c.png", ""} {
		if result.Titles[i].CoverURL != want {
			t.Errorf("%s: got %q want %q", result.Titles[i].Title, result.Titles[i].CoverURL, want)
		}
	}
	if result.NextURL != BaseURL+"/super-sentai/page/2" {
		t.Fatal("cover parsing changed pagination")
	}
}

func TestCatalogSupportsLazyAndResponsiveImages(t *testing.T) {
	for _, test := range []struct{ image, want string }{
		{`<img data-lazy-src="/lazy.jpg">`, BaseURL + "/lazy.jpg"},
		{`<img data-original="/original.jpg">`, BaseURL + "/original.jpg"},
		{`<img src="data:image/gif;base64,placeholder" srcset="/small.jpg 300w, /large.jpg 600w">`, BaseURL + "/small.jpg"},
		{`<img src="http://127.0.0.1/private">`, ""},
	} {
		doc := document(t, `<article><a href="/team.html">`+test.image+`</a><h2><a href="/team.html">Team</a></h2></article>`)
		result := parseCatalog(doc, BaseURL+"/super-sentai")
		if len(result.Titles) != 1 || result.Titles[0].CoverURL != test.want {
			t.Fatalf("wrong cover for %s: %+v", test.image, result)
		}
	}
}

func TestPlaybackThumbnailPrefersVideoPoster(t *testing.T) {
	for _, test := range []struct{ body, want string }{
		{`<meta property="og:image" content="/covers/team.jpg"><video poster="/thumbs/episode-1.jpg"></video>`, BaseURL + "/thumbs/episode-1.jpg"},
		{`<div data-poster="/thumbs/episode-2.jpg"></div>`, BaseURL + "/thumbs/episode-2.jpg"},
		{`<meta property="og:image" content="/thumbs/preview.jpg">`, BaseURL + "/thumbs/preview.jpg"},
		{`<video poster="https://127.0.0.1/private.jpg"></video>`, ""},
	} {
		result, err := clientWith(test.body+`<iframe src="https://s.zokaj.net/embed/episode"></iframe>`, 200).Playback(context.Background(), BaseURL+"/team.html?ep=1")
		if err != nil || result.ThumbnailURL != test.want || result.EmbedURL != "https://s.zokaj.net/embed/episode" {
			t.Fatalf("unexpected playback metadata: %+v %v", result, err)
		}
	}
}
