package crawler

import (
	"io"
	"net/http"
	"strings"
	"golang.org/x/net/html"
	"mini-search-engine/internal/models"
)

type Crawler struct {
	StartURL string
	MaxPages int
	Client   *http.Client
}

func NewCrawler(startURL string, maxPages int) *Crawler {
	return &Crawler{
		StartURL: startURL,
		MaxPages: maxPages,
		Client:   &http.Client{},
	}
}

// CrawlOnce fetches the StartURL and returns a RawDocument (title and body text)
func (c *Crawler) CrawlOnce() []models.RawDocument {
	resp, err := c.Client.Get(c.StartURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	doc, err := html.Parse(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	var title, content string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" && n.FirstChild != nil {
			title = n.FirstChild.Data
		}
		if n.Type == html.TextNode {
			content += n.Data + " "
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	rawDoc := models.RawDocument{
		URL:     c.StartURL,
		Title:   title,
		Content: strings.TrimSpace(content),
	}
	return []models.RawDocument{rawDoc}
}

