package update

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Item is a single news entry of the update feed.
type Item struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Link        string `json:"link"`
	Published   string `json:"published"`
}

type rssFeed struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Description string `xml:"description"`
			Link        string `xml:"link"`
			PubDate     string `xml:"pubDate"`
		} `xml:"item"`
	} `xml:"channel"`
}

var httpClient = &http.Client{Timeout: 10 * time.Second}

// Fetch downloads the RSS feed from url and returns its items.
func Fetch(url string) ([]Item, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d from update feed", resp.StatusCode)
	}

	return ParseFeed(resp.Body)
}

// ParseFeed reads an RSS feed and converts its items.
func ParseFeed(r io.Reader) ([]Item, error) {
	var feed rssFeed
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, err
	}

	items := make([]Item, 0, len(feed.Channel.Items))
	for _, raw := range feed.Channel.Items {
		published, err := time.Parse(time.RFC1123Z, raw.PubDate)
		if err != nil {
			return nil, fmt.Errorf("invalid pubDate %q for item %q: %w", raw.PubDate, raw.Title, err)
		}

		items = append(items, Item{
			Title:       raw.Title,
			Description: raw.Description,
			Link:        raw.Link,
			Published:   published.Format(time.RFC3339),
		})
	}

	return items, nil
}
