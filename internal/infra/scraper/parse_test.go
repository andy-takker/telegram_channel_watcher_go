package scraper

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

const page = `<html><body>
<div class="tgme_widget_message_wrap">
  <div class="tgme_widget_message" data-post="news/12">
    <div class="tgme_widget_message_text">second
      post</div>
    <div class="tgme_widget_message_date"><a href="https://t.me/news/12">date</a></div>
  </div>
</div>
<div class="tgme_widget_message_wrap">
  <div class="tgme_widget_message" data-post="news/7">
    <div class="tgme_widget_message_text">first post</div>
  </div>
</div>
<div class="tgme_widget_message_wrap">
  <div class="tgme_widget_message" data-post="broken"></div>
</div>
</body></html>`

func TestParseDocument(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	got := ParseDocument(doc, "news")
	if len(got) != 2 {
		t.Fatalf("got %d posts, want 2: %+v", len(got), got)
	}
	if got[0].ID != 7 || got[1].ID != 12 {
		t.Fatalf("posts not sorted by ID: %+v", got)
	}
	if got[0].URL != "https://t.me/news/7" {
		t.Fatalf("fallback URL = %q", got[0].URL)
	}
	if got[1].Text != "second post" {
		t.Fatalf("text not normalized: %q", got[1].Text)
	}
}
