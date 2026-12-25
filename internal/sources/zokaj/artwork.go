package zokaj

import (
	"context"
	"net"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Artwork reads the page's published poster without requesting any image or media.
func (c *Client) Artwork(ctx context.Context, page string) (string, error) {
	doc, base, err := c.page(ctx, page)
	if err != nil {
		return "", err
	}
	name := ""
	walk(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "h1" && name == "" {
			name = text(n)
		}
	})
	return parseCover(doc, base, name), nil
}

func imageURL(base, raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	u = b.ResolveReference(u)
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") || host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ""
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()) {
		return ""
	}
	u.Fragment = ""
	return u.String()
}

func parseCover(doc *html.Node, base, name string) string {
	openGraph, twitter, poster, matching := "", "", "", ""
	name = strings.ToLower(strings.Join(strings.Fields(name), " "))
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "meta" {
			key := strings.ToLower(attr(n, "property"))
			if key == "" {
				key = strings.ToLower(attr(n, "name"))
			}
			address := imageURL(base, attr(n, "content"))
			if address == "" {
				return
			}
			if (key == "og:image" || key == "og:image:secure_url") && openGraph == "" {
				openGraph = address
			}
			if (key == "twitter:image" || key == "twitter:image:src") && twitter == "" {
				twitter = address
			}
		}
		if n.Data != "img" {
			return
		}
		address := imageNodeURL(n, base)
		if address == "" {
			return
		}
		for _, class := range strings.Fields(attr(n, "class")) {
			if class == "wp-post-image" && poster == "" {
				poster = address
			}
		}
		alt := strings.ToLower(strings.Join(strings.Fields(attr(n, "alt")), " "))
		if name != "" && alt == name && matching == "" {
			matching = address
		}
	})
	for _, address := range []string{openGraph, twitter, poster, matching} {
		if address != "" {
			return address
		}
	}
	return ""
}

func imageNodeURL(n *html.Node, base string) string {
	for _, key := range []string{"data-src", "data-lazy-src", "data-original", "src"} {
		if address := imageURL(base, attr(n, key)); address != "" {
			return address
		}
	}
	for _, key := range []string{"data-srcset", "srcset"} {
		for _, candidate := range strings.Split(attr(n, key), ",") {
			parts := strings.Fields(candidate)
			if len(parts) > 0 {
				if address := imageURL(base, parts[0]); address != "" {
					return address
				}
			}
		}
	}
	return ""
}

// Associate a listing thumbnail with the exact title page its image links to.
// This avoids fetching every series page just to display the browse catalog.
func catalogCovers(doc *html.Node, base string) map[string]string {
	covers := map[string]string{}
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode || n.Data != "a" {
			return
		}
		address := resolvePage(base, attr(n, "href"))
		if address == "" || covers[address] != "" {
			return
		}
		walk(n, func(image *html.Node) {
			if covers[address] == "" && image.Type == html.ElementNode && image.Data == "img" {
				covers[address] = imageNodeURL(image, base)
			}
		})
	})
	return covers
}

func cardCover(heading *html.Node, base, name string) string {
	for parent := heading.Parent; parent != nil; parent = parent.Parent {
		if parent.Type != html.ElementNode {
			continue
		}
		if parent.Data == "article" || parent.Data == "li" {
			return parseCover(parent, base, name)
		}
		if parent.Data == "body" || parent.Data == "main" {
			break
		}
	}
	return ""
}

func parseVideoThumbnail(doc *html.Node, base string) string {
	poster := ""
	walk(doc, func(n *html.Node) {
		if poster != "" || n.Type != html.ElementNode {
			return
		}
		if n.Data == "video" {
			poster = imageURL(base, attr(n, "poster"))
		}
		if poster == "" {
			poster = imageURL(base, attr(n, "data-poster"))
		}
	})
	if poster != "" {
		return poster
	}
	// Use the page's published preview image when there is no video poster.
	return parseCover(doc, base, "")
}
