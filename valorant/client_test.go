package valorant

import (
	"github.com/gravityctl/free-games/common"
	"strings"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	offers := []Offer{
		{Code: "EXAMPLE-ONE", Title: "Card", SourceURL: "https://example.com", Free: true, Verified: true},
		{Code: "EXAMPLE-TWO", SourceURL: "https://example.com", Free: true},
		{Code: "EXAMPLE-THREE", SourceURL: "https://example.com", Verified: true},
	}
	if got := Normalize(offers, time.Now(), false); len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
}

func TestParseArticleOnlyReadsActiveCodes(t *testing.T) {
	page := `<meta property="og:image" content="https://cdn.example/card.jpg"><h2>Active codes</h2><ul><li><code>CC-NEVER-SLEEP-AGAIN</code>: Operation Nightfall player card</li></ul><h2>Expired Valorant Codes</h2><ul><li>CC-OLD-CODE: Old card</li></ul>`
	offers, err := ParseArticle(BeebomURL, strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	if len(offers) != 1 {
		t.Fatalf("got %d offers", len(offers))
	}
	if offers[0].Code != "CC-NEVER-SLEEP-AGAIN" || !strings.Contains(offers[0].RewardType, "Operation Nightfall") {
		t.Fatalf("unexpected offer: %#v", offers[0])
	}
	if offers[0].ImageURL != "https://cdn.example/card.jpg" {
		t.Fatalf("got artwork %q", offers[0].ImageURL)
	}
}

func TestNormalizeUsesCodeAsStableIdentityAndDoesNotTrackExpiry(t *testing.T) {
	offers := []Offer{
		{Code: "AABB-CCDD", Title: "Card", SourceURL: "https://example.com", Free: true, Verified: true, EndDate: time.Now().Add(-time.Hour)},
		{Code: "aabb-ccdd", Title: "Duplicate", SourceURL: "https://other.example", Free: true, Verified: true},
	}
	got := Normalize(offers, time.Now(), true)
	if len(got) != 1 || got[0].Code != "AABB-CCDD" || got[0].EndDate.IsZero() == false {
		t.Fatalf("unexpected normalized rewards: %#v", got)
	}
}

func TestCommunityOffersAreLabeledAndDeduplicatedByPrimaryCode(t *testing.T) {
	posts := []common.RedditPost{{Title: "Free VALORANT code: AABB-CCDD", URL: "https://reddit.com/r/VALORANT/1"}}
	community := communityOffers(posts)
	primary := Offer{Code: "AABB-CCDD", Title: "Player Card — AABB-CCDD", SourceURL: "https://beebom.com/article", Free: true, Verified: true}
	got := Normalize(append([]Offer{primary}, community...), time.Now(), true)
	if len(got) != 1 {
		t.Fatalf("got %d duplicate codes", len(got))
	}
}
