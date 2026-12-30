package update

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const sampleFeed = `<?xml version="1.0" encoding="utf-8" standalone="yes"?>
<rss version="2.0">
  <channel>
    <title>Update</title>
    <item>
      <title>Title</title>
      <link>http://localhost/update</link>
      <pubDate>Tue, 22 Dec 2026 18:15:25 +0000</pubDate>
      <description>Description</description>
    </item>
  </channel>
</rss>`

func TestParseFeed(t *testing.T) {
	items, err := ParseFeed(strings.NewReader(sampleFeed))

	assert.NoError(t, err)
	assert.Equal(t, []Item{
		{
			Title:       "Title",
			Description: "Description",
			Link:        "http://localhost/update",
			Published:   "2026-12-22T18:15:25Z",
		},
	}, items)
}

func TestParseFeedInvalidPubDate(t *testing.T) {
	feed := strings.Replace(sampleFeed, "Tue, 22 Dec 2026 18:15:25 +0000", "not a date", 1)

	_, err := ParseFeed(strings.NewReader(feed))

	assert.Error(t, err)
}

func TestFetchNonOKStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, err := Fetch(server.URL)

	assert.Error(t, err)
}

func TestFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer server.Close()

	items, err := Fetch(server.URL)

	assert.NoError(t, err)
	assert.Len(t, items, 1)
}
