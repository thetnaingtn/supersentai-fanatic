// Package zokaj reads public catalog pages and published embed links.
// It does not execute site scripts or extract private media URLs.
package zokaj

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

const BaseURL = "https://zokaj.com"
const maxPageSize = 4 << 20

var number = regexp.MustCompile(`^\d{1,3}$`)

type Title struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	CoverURL string `json:"coverUrl"`
}
type Catalog struct {
	Titles  []Title `json:"titles"`
	NextURL string  `json:"nextUrl"`
}
type Episode struct {
	Number         int    `json:"number"`
	Title          string `json:"title"`
	URL            string `json:"url"`
	Summary        string `json:"summary"`
	MetadataURL    string `json:"metadataUrl"`
	SummaryChecked bool   `json:"-"`
}
type Series struct {
	ReleaseYear int       `json:"releaseYear"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	CoverURL    string    `json:"coverUrl"`
	Kind        string    `json:"kind"`
	Episodes    []Episode `json:"episodes"`
}
type Playback struct {
	PageURL      string `json:"pageUrl"`
	EmbedURL     string `json:"embedUrl"`
	ThumbnailURL string `json:"thumbnailUrl"`
}
type Client struct {
	http         *http.Client
	indexMu      sync.RWMutex
	index        []Title
	indexExpires time.Time
}

func NewClient() *Client {
	return &Client{http: &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 4 {
				return errors.New("too many Zokaj redirects")
			}
			_, err := PageURL(req.URL.String())
			return err
		},
	}}
}

// PageURL restricts every request and redirect to Zokaj's HTTPS website.
func PageURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || (u.Host != "zokaj.com" && u.Host != "www.zokaj.com") || strings.ContainsAny(u.Path, "\\\x00") {
		return "", errors.New("use an HTTPS page on zokaj.com")
	}
	u.Host = "zokaj.com"
	u.Fragment = ""
	return u.String(), nil
}
func resolvePage(base, raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	result, err := PageURL(b.ResolveReference(u).String())
	if err != nil {
		return ""
	}
	return result
}
func embedURL(base, raw string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u = b.ResolveReference(u)
	if u.Scheme != "https" || u.Host != "s.zokaj.net" || u.User != nil || u.Port() != "" {
		return ""
	}
	u.Fragment = ""
	return u.String()
}
func (c *Client) page(ctx context.Context, raw string) (*html.Node, string, error) {
	address, err := PageURL(raw)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "SentaiFanatic/0.1 (personal desktop catalog)")
	req.Header.Set("Accept", "text/html")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("connect to Zokaj: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("Zokaj returned HTTP %d; try again or open the page in your browser", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "" && !strings.Contains(strings.ToLower(ct), "text/html") {
		return nil, "", errors.New("Zokaj returned an unexpected page format")
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxPageSize+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) > maxPageSize {
		return nil, "", errors.New("Zokaj page is too large")
	}
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil, "", err
	}
	return doc, res.Request.URL.String(), nil
}
func (c *Client) Browse(ctx context.Context, page string) (Catalog, error) {
	if page == "" {
		page = BaseURL + "/super-sentai"
	}
	doc, base, err := c.page(ctx, page)
	if err != nil {
		return Catalog{}, err
	}
	result := parseCatalog(doc, base)
	if len(result.Titles) == 0 {
		return result, errors.New("no titles found; Zokaj may have changed its layout or returned a challenge page")
	}
	return result, nil
}
func (c *Client) Series(ctx context.Context, page string) (Series, error) {
	doc, base, err := c.page(ctx, page)
	if err != nil {
		return Series{}, err
	}
	return parseSeries(doc, base)
}
func (c *Client) Playback(ctx context.Context, page string) (Playback, error) {
	doc, base, err := c.page(ctx, page)
	if err != nil {
		return Playback{}, err
	}
	result := Playback{PageURL: base, ThumbnailURL: parseVideoThumbnail(doc, base)}
	// Use only published iframe sources or explicit links to Zokaj's player.
	// Never run/decode scripts or guess a missing stream URL.
	walk(doc, func(n *html.Node) {
		if result.EmbedURL != "" {
			return
		}
		if n.Type == html.ElementNode && n.Data == "iframe" {
			result.EmbedURL = embedURL(base, attr(n, "src"))
		}
	})
	if result.EmbedURL == "" {
		walk(doc, func(n *html.Node) {
			if result.EmbedURL == "" && n.Type == html.ElementNode && n.Data == "a" {
				result.EmbedURL = embedURL(base, attr(n, "href"))
			}
		})
	}
	return result, nil
}
func walk(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walk(child, visit)
	}
}
func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}
func text(n *html.Node) string {
	var b strings.Builder
	walk(n, func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
			b.WriteByte(' ')
		}
	})
	return strings.Join(strings.Fields(b.String()), " ")
}
func parseCatalog(doc *html.Node, base string) Catalog {
	result := Catalog{Titles: []Title{}}
	covers := catalogCovers(doc, base)
	seen := map[string]bool{}
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "h2" || n.Data == "h3" {
			walk(n, func(link *html.Node) {
				if link.Type != html.ElementNode || link.Data != "a" {
					return
				}
				address := resolvePage(base, attr(link, "href"))
				u, _ := url.Parse(address)
				name := text(link)
				if address != "" && u != nil && strings.HasSuffix(u.Path, ".html") && name != "" && !seen[address] {
					seen[address] = true
					cover := covers[address]
					if cover == "" {
						cover = cardCover(n, base, name)
					}
					result.Titles = append(result.Titles, Title{Title: name, URL: address, CoverURL: cover})
				}
			})
		}
		if n.Data == "a" && result.NextURL == "" {
			label := strings.ToLower(text(n))
			if attr(n, "rel") == "next" || label == "next" || label == "›" || label == "»" || strings.Contains(attr(n, "class"), "next page-numbers") {
				result.NextURL = resolvePage(base, attr(n, "href"))
			}
		}
	})
	return result
}
func parseSeries(doc *html.Node, base string) (Series, error) {
	result := Series{ReleaseYear: parseReleaseYear(doc), URL: base, Kind: "episode", Episodes: []Episode{}}
	names := episodeGuideTitles(doc, base)
	seen := map[int]bool{}
	add := func(value int) {
		if value < 0 || value > 999 || seen[value] {
			return
		}
		seen[value] = true
		u, _ := url.Parse(base)
		q := u.Query()
		q.Set("ep", strconv.Itoa(value))
		u.RawQuery = q.Encode()
		u.Fragment = ""
		title := fmt.Sprintf("Episode %02d", value)
		if name := names[value]; name != "" {
			title += " (" + name + ")"
		}
		result.Episodes = append(result.Episodes, Episode{Number: value, Title: title, URL: u.String()})
	}
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "h1" && result.Title == "" {
			result.Title = text(n)
		}
		if n.Data == "button" && number.MatchString(text(n)) {
			value, _ := strconv.Atoi(text(n))
			add(value)
		}
		if n.Data == "a" {
			address := resolvePage(base, attr(n, "href"))
			u, err := url.Parse(address)
			if address != "" && err == nil {
				b, _ := url.Parse(base)
				value := u.Query().Get("ep")
				if u.Path == b.Path && number.MatchString(value) {
					i, _ := strconv.Atoi(value)
					add(i)
				}
			}
		}
	})
	if result.Title == "" {
		return result, errors.New("series title not found; check the URL or open Zokaj in your browser")
	}
	result.CoverURL = parseCover(doc, base, result.Title)
	if len(result.Episodes) == 0 {
		// A movie has no numbered episode selector. Require an explicit player link
		// rather than treating every generic article as a playable movie.
		hasPlayer := false
		walk(doc, func(n *html.Node) {
			if (n.Data == "iframe" && embedURL(base, attr(n, "src")) != "") || (n.Data == "a" && embedURL(base, attr(n, "href")) != "") {
				hasPlayer = true
			}
		})
		if !hasPlayer {
			return result, errors.New("no published episodes or player found on this page")
		}
		result.Kind = "movie"
		result.Episodes = append(result.Episodes, Episode{Title: result.Title, URL: base})
	}
	sort.Slice(result.Episodes, func(i, j int) bool { return result.Episodes[i].Number < result.Episodes[j].Number })
	return result, nil
}
