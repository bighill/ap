package parser

import (
	"strings"
	"testing"
)

const minimalRSSFeed = `<?xml version="1.0"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/">
  <channel>
    <title>International News</title>
    <item>
      <title>World headline</title>
      <link>https://apnews.com/article/example-slug?utm_source=flipboard&amp;utm_content=AssociatedPress%2Fmagazine%2FInternational+News</link>
      <pubDate>Wed, 23 Dec 2026 19:17:40 GMT</pubDate>
      <description>Opening lines of the story …</description>
      <author>REPORTER NAME</author>
      <media:content url="https://ic-cdn.flipboard.com/img/large.jpeg" medium="image" type="image/jpeg" width="599" height="399"/>
    </item>
  </channel>
</rss>`

func TestParseFeed_minimalItem(t *testing.T) {
	t.Parallel()

	items, err := ParseFeed([]byte(minimalRSSFeed))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("len %d", len(items))
	}
	got := items[0]
	if got.URL != "https://apnews.com/article/example-slug" {
		t.Fatalf("URL %q", got.URL)
	}
	if got.Title != "World headline" {
		t.Fatalf("Title %q", got.Title)
	}
	if got.Blurb != "Opening lines of the story …" {
		t.Fatalf("Blurb %q", got.Blurb)
	}
	if got.ImageURL != "https://ic-cdn.flipboard.com/img/large.jpeg" {
		t.Fatalf("ImageURL %q", got.ImageURL)
	}
	want := int64(1798053460000)
	if got.PostedAt != want || got.UpdatedAt != want {
		t.Fatalf("timestamps got %+v want %d", got, want)
	}
	if got.IngestedAt != 0 {
		t.Fatalf("IngestedAt %d", got.IngestedAt)
	}
}

func TestParseFeed_emptyInput(t *testing.T) {
	t.Parallel()

	items, err := ParseFeed(nil)
	if err == nil && len(items) != 0 {
		t.Fatalf("got %d items from nil input", len(items))
	}
}

func TestParseFeed_skipsNonArticleLinks(t *testing.T) {
	t.Parallel()

	feed := strings.Replace(minimalRSSFeed,
		"https://apnews.com/article/example-slug?utm_source=flipboard&amp;utm_content=AssociatedPress%2Fmagazine%2FInternational+News",
		"https://example.com/not-ap", 1)

	items, err := ParseFeed([]byte(feed))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("got %d items, want 0", len(items))
	}
}

func TestParseFeed_dedupesSameURL(t *testing.T) {
	t.Parallel()

	item := `<item>
  <title>Duplicate</title>
  <link>https://apnews.com/article/dup?utm_source=flipboard</link>
  <pubDate>Wed, 23 Dec 2026 19:17:40 GMT</pubDate>
  <description>blurb</description>
</item>`
	feed := `<?xml version="1.0"?><rss version="2.0"><channel>` + item + item + `</channel></rss>`

	items, err := ParseFeed([]byte(feed))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("len %d", len(items))
	}
}
