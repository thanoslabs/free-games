package capes

import (
	"strings"
	"testing"
	"time"

	"github.com/gravityctl/free-games/common"
)

func TestNormalizeKeepsOnlyJavaAndMergesAcquisitionSources(t *testing.T) {
	rewards := []common.Reward{
		{Title: "Hero Cape", Description: "Earned by playing Dungeons", ClaimURL: "https://example.com/one", SourceURL: "https://example.com/one", Editions: []string{"Java"}},
		{Title: "hero cape", Description: "Available on both editions", ClaimURL: "https://example.com/two", SourceURL: "https://example.com/two", Editions: []string{"Java"}},
		{Title: "Bedrock Only Cape", ClaimURL: "https://example.com", Editions: []string{"Bedrock"}},
		{Title: "Other", ClaimURL: "https://example.com", Editions: []string{"Dungeons"}},
	}
	got := Normalize(rewards, time.Now())
	if len(got) != 1 {
		t.Fatalf("got %d rewards", len(got))
	}
	if !strings.Contains(got[0].Description, "Available on both editions") || !strings.Contains(got[0].SourceURL, "https://example.com/two") {
		t.Fatalf("acquisition sources were not merged: %#v", got[0])
	}
}

func TestParseCapeArticleRequiresFreeObtainableJavaEvidence(t *testing.T) {
	page := []byte(`<h2>Example Cape</h2><p>Free for players who log into Minecraft Java Edition before December 31, 2027.</p><img src="https://cdn.example/cape.png"><h2>Expired Cape</h2><p>Free Java cape, but this promotion has ended.</p><h2>Paid Cape</h2><p>Purchase required for Minecraft Java Edition.</p><h2>Bedrock Cape</h2><p>Free cape for Bedrock Edition.</p>`)
	got := ParseCapeArticle("https://minecraft.net/article", page, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if len(got) != 1 {
		t.Fatalf("got %d rewards: %#v", len(got), got)
	}
	if got[0].Title != "Example Cape" || got[0].ImageURL != "https://cdn.example/cape.png" {
		t.Fatalf("unexpected cape: %#v", got[0])
	}
}

func TestParseTwitchRequiresActiveFreeJavaCape(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var data twitchResponse
	data.Games = []struct {
		Name    string    `json:"gameDisplayName"`
		EndAt   time.Time `json:"endAt"`
		Rewards []struct {
			Name        string    `json:"name"`
			Description string    `json:"description"`
			DetailsURL  string    `json:"detailsURL"`
			ImageURL    string    `json:"imageURL"`
			StartAt     time.Time `json:"startAt"`
			EndAt       time.Time `json:"endAt"`
			Status      string    `json:"status"`
			Drops       []struct {
				RequiredSubs int    `json:"requiredSubs"`
				Name         string `json:"name"`
			} `json:"timeBasedDrops"`
		} `json:"rewards"`
	}{{Name: "Minecraft", Rewards: []struct {
		Name        string    `json:"name"`
		Description string    `json:"description"`
		DetailsURL  string    `json:"detailsURL"`
		ImageURL    string    `json:"imageURL"`
		StartAt     time.Time `json:"startAt"`
		EndAt       time.Time `json:"endAt"`
		Status      string    `json:"status"`
		Drops       []struct {
			RequiredSubs int    `json:"requiredSubs"`
			Name         string `json:"name"`
		} `json:"timeBasedDrops"`
	}{{Name: "Free Java Cape", Description: "Watch to earn a Java Edition cape", Status: "ACTIVE", StartAt: now.Add(-time.Hour), EndAt: now.Add(time.Hour), Drops: []struct {
		RequiredSubs int    `json:"requiredSubs"`
		Name         string `json:"name"`
	}{{Name: "Cape", RequiredSubs: 0}}}}}}
	if got := ParseTwitch(data, now); len(got) != 1 {
		t.Fatalf("got %d rewards", len(got))
	}
}

func TestParseRedditKeepsOnlyCommunityReportsWithJavaFreeCapeEvidence(t *testing.T) {
	posts := []common.RedditPost{
		{Title: "Free Java Cape event announced", Text: "Watch the Twitch stream to earn a cape.", URL: "https://reddit.com/r/Minecraft/1"},
		{Title: "Paid Java cape", Text: "Purchase required.", URL: "https://reddit.com/r/Minecraft/2"},
		{Title: "Free Bedrock cape", Text: "Redeem this cape for Bedrock.", URL: "https://reddit.com/r/Minecraft/3"},
	}
	got := ParseReddit(posts)
	if len(got) != 1 || !strings.Contains(got[0].Description, "Community-reported") {
		t.Fatalf("unexpected community rewards: %#v", got)
	}
}
