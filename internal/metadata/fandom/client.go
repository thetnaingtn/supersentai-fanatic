// Package fandom enriches library metadata from RangerWiki's public MediaWiki API.
package fandom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

const BaseURL = "https://powerrangers.fandom.com"
const maxResponseSize = 4 << 20

type Client struct{ http *http.Client }
type page struct {
	Title, URL string
	Document   *html.Node
}

func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many Fandom redirects")
		}
		_, err := PageURL(req.URL.String())
		return err
	}}}
}
func PageURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "powerrangers.fandom.com" || u.User != nil || u.Port() != "" {
		return "", errors.New("invalid RangerWiki URL")
	}
	if u.Path != "/api.php" && !strings.HasPrefix(u.Path, "/wiki/") {
		return "", errors.New("invalid RangerWiki path")
	}
	u.Fragment = ""
	return u.String(), nil
}
func wikiURL(title string) string {
	u := url.URL{Scheme: "https", Host: "powerrangers.fandom.com", Path: "/wiki/" + strings.ReplaceAll(title, " ", "_")}
	return u.String()
}
func linkedPage(raw string) (string, string) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", ""
	}
	base, _ := url.Parse(BaseURL)
	u = base.ResolveReference(u)
	_, err = PageURL(u.String())
	if err != nil || !strings.HasPrefix(u.Path, "/wiki/") {
		return "", ""
	}
	title := strings.ReplaceAll(strings.TrimPrefix(u.Path, "/wiki/"), "_", " ")
	if strings.Contains(title, "|") || strings.HasPrefix(title, "File:") || strings.HasPrefix(title, "Category:") || strings.HasPrefix(title, "Special:") {
		return "", ""
	}
	u.RawQuery = ""
	u.Fragment = ""
	return title, u.String()
}
func normalize(value string) string {
	value = strings.Join(strings.Fields(strings.ToLower(value)), " ")
	words := strings.Fields(value)
	for i, w := range words {
		if w == "ten" {
			words[i] = "10"
		}
	}
	var b strings.Builder
	for _, r := range norm.NFKD.String(strings.Join(words, " ")) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func (c *Client) api(ctx context.Context, values url.Values, dest any) error {
	values.Set("format", "json")
	values.Set("formatversion", "2")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, BaseURL+"/api.php?"+values.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "SentaiFanatic/0.1 (personal episode metadata)")
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("connect to Fandom: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Fandom returned HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponseSize+1))
	if err != nil {
		return err
	}
	if len(body) > maxResponseSize {
		return errors.New("Fandom response is too large")
	}
	var problem struct {
		Error *struct {
			Code string `json:"code"`
			Info string `json:"info"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &problem); err != nil {
		return errors.New("Fandom returned an unexpected response")
	}
	if problem.Error != nil {
		return fmt.Errorf("Fandom API: %s", problem.Error.Code)
	}
	return json.Unmarshal(body, dest)
}
func (c *Client) parse(ctx context.Context, title string) (page, error) {
	var result struct {
		Parse struct {
			Title string `json:"title"`
			Text  string `json:"text"`
		} `json:"parse"`
	}
	err := c.api(ctx, url.Values{"action": {"parse"}, "page": {title}, "redirects": {"1"}, "prop": {"text"}, "disableeditsection": {"1"}}, &result)
	if err != nil {
		return page{}, err
	}
	if result.Parse.Title == "" || result.Parse.Text == "" {
		return page{}, errors.New("Fandom page has no article content")
	}
	doc, err := html.Parse(strings.NewReader(result.Parse.Text))
	if err != nil {
		return page{}, err
	}
	return page{Title: result.Parse.Title, URL: wikiURL(result.Parse.Title), Document: doc}, nil
}
func (c *Client) resolve(ctx context.Context, title string) (page, error) {
	direct, err := c.parse(ctx, title)
	if err == nil && normalize(direct.Title) == normalize(title) {
		return direct, nil
	}
	var results struct {
		Query struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := c.api(ctx, url.Values{"action": {"query"}, "list": {"search"}, "srsearch": {title}, "srnamespace": {"0"}, "srlimit": {"5"}}, &results); err != nil {
		return page{}, err
	}
	matched := ""
	for _, candidate := range results.Query.Search {
		if normalize(candidate.Title) == normalize(title) {
			if matched != "" && matched != candidate.Title {
				return page{}, errors.New("ambiguous Fandom title match")
			}
			matched = candidate.Title
		}
	}
	if matched == "" {
		return page{}, errors.New("no exact Fandom title match")
	}
	result, err := c.parse(ctx, matched)
	if err != nil {
		return page{}, err
	}
	if normalize(result.Title) != normalize(title) {
		return page{}, errors.New("Fandom redirected to a different title")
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
	var read func(*html.Node)
	read = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style" || n.Data == "sup") {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			read(child)
		}
	}
	read(n)
	return strings.Join(strings.Fields(b.String()), " ")
}
