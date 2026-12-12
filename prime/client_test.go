package prime

import (
	"strings"
	"testing"
	"time"

	"github.com/gravityctl/free-games/common"
)

func TestParseRSSExtractsOffersAcrossPlatforms(t *testing.T) {
	input := `<rss><channel><item><guid>offer-1</guid><title>Example Game</title><link>https://luna.amazon.com/claims/offer-1</link><description><![CDATA[<p>Claim on Epic Games Store through December 31, 2027</p><img src="https://cdn.example/game.jpg">]]></description></item></channel></rss>`
	offers, err := ParseRSS(strings.NewReader(input))
	if err != nil { t.Fatal(err) }
	if len(offers) != 1 { t.Fatalf("got %d offers", len(offers)) }
	if offers[0].Platform != "epic" || offers[0].ImageURL != "https://cdn.example/game.jpg" { t.Fatalf("unexpected parsed offer: %#v", offers[0]) }
}

func TestFilterPlatformsDefaultsToEpicButSupportsAll(t *testing.T) {
	rewards := []common.Reward{{Platform: "epic"}, {Platform: "gog"}, {Platform: "luna"}}
	if got := FilterPlatforms(rewards, ""); len(got) != 1 || got[0].Platform != "epic" { t.Fatalf("default filter returned %#v", got) }
	if got := FilterPlatforms(rewards, "all"); len(got) != len(rewards) { t.Fatalf("all filter returned %#v", got) }
}

func TestNormalizeKeepsAllPlatformsForDiscovery(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rewards := Normalize([]Offer{{ID:"a",Title:"Epic",Platform:"epic",URL:"https://example/a"},{ID:"b",Title:"GOG",Platform:"gog",URL:"https://example/b"}}, now)
	if len(rewards) != 2 { t.Fatalf("got %d rewards", len(rewards)) }
}
