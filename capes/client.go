package capes

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gravityctl/free-games/common"
)

const (
	WikiURL        = "https://minecraft.wiki/w/Cape"
	OfficialURL    = "https://www.minecraft.net/en-us/article/minecraft-dungeons-ii-capes-promos"
	TwitchDropsURL = "https://dropsalerts.com/api/twitch/drops"
)

var (
	sectionHeading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>(.*?)</h[1-6]>`)
	anyHeading     = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>.*?</h[1-6]>`)
	markup         = regexp.MustCompile(`(?s)<[^>]*>`)
	imageURL       = regexp.MustCompile(`(?is)<img[^>]+src=["']([^"']+)["']`)
	datePattern    = regexp.MustCompile(`(?i)(?:until|through|before|by|redeem by)\s+([A-Z][a-z]+\s+\d{1,2},\s+\d{4})`)
)

type twitchResponse struct {
	Games []struct {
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
	} `json:"games"`
}

func Fetch(feedURL string) ([]common.Reward, error) {
	if strings.TrimSpace(feedURL) == "" {
		return FetchLive(false)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(feedURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cape feed: HTTP %d", resp.StatusCode)
	}
	var rewards []common.Reward
	if err = json.NewDecoder(resp.Body).Decode(&rewards); err != nil {
		return nil, err
	}
	return Normalize(rewards, time.Now()), nil
}

// FetchLive merges the public Minecraft Wiki index, Mojang announcements and
// active Twitch campaigns. Each source is optional at runtime; only data that
// explicitly says it is Java-compatible and free is retained.
func FetchLive(includeCommunity bool) ([]common.Reward, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	var discovered []common.Reward
	var success int
	for _, source := range []string{WikiURL, OfficialURL} {
		body, err := get(client, source)
		if err != nil {
			continue
		}
		success++
		discovered = append(discovered, ParseCapeArticle(source, body, time.Now())...)
	}
	if body, err := get(client, TwitchDropsURL); err == nil {
		success++
		var data twitchResponse
		if json.Unmarshal(body, &data) == nil {
			discovered = append(discovered, ParseTwitch(data, time.Now())...)
		}
	}
	if includeCommunity {
		posts, err := common.SearchReddit("Minecraft", "cape java free OR promotion")
		if err == nil {
			discovered = append(discovered, ParseReddit(posts)...)
		}
	}
	if success == 0 {
		return nil, fmt.Errorf("all Minecraft cape sources are unavailable")
	}
	return Normalize(discovered, time.Now()), nil
}

func ParseReddit(posts []common.RedditPost) []common.Reward {
	out := make([]common.Reward, 0)
	for _, post := range posts {
		plain := strings.ToLower(post.Title + " " + post.Text)
		if !strings.Contains(plain, "cape") || !strings.Contains(plain, "java") || !isFree(plain) || !isObtainable(plain) {
			continue
		}
		name := strings.TrimSpace(post.Title)
		if !strings.Contains(strings.ToLower(name), "cape") {
			name = "Community-reported Minecraft cape"
		}
		description := "Community-reported on Reddit. " + post.Title + " " + post.Text
		out = append(out, common.Reward{Title: name, Description: description, ClaimURL: post.URL, SourceURL: post.URL, ImageURL: post.Thumbnail, Type: common.RewardCape, Provider: "minecraft-capes", Editions: []string{"java"}})
	}
	return out
}

func get(client *http.Client, source string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; free-games/1.0; +https://github.com/thanoslabs/free-games)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// ParseCapeArticle splits an HTML page into heading sections and keeps only
// sections with affirmative Java, free and currently obtainable evidence.
func ParseCapeArticle(source string, page []byte, now time.Time) []common.Reward {
	content := string(page)
	indices := sectionHeading.FindAllStringSubmatchIndex(content, -1)
	out := make([]common.Reward, 0)
	for i, idx := range indices {
		title := clean(content[idx[2]:idx[3]])
		if !strings.Contains(strings.ToLower(title), "cape") {
			continue
		}
		end := len(content)
		if i+1 < len(indices) {
			end = indices[i+1][0]
		}
		section := content[idx[1]:end]
		plain := strings.ToLower(clean(section))
		if !strings.Contains(plain, "java") || !isFree(plain) || !isObtainable(plain) {
			continue
		}
		r := common.Reward{Title: title, Description: clean(section), ClaimURL: source, SourceURL: source, Provider: "minecraft-capes", Type: common.RewardCape, Editions: []string{"java"}}
		if m := imageURL.FindStringSubmatch(section); len(m) > 1 {
			r.ImageURL = html.UnescapeString(m[1])
		}
		if m := datePattern.FindStringSubmatch(plain); len(m) > 1 {
			r.EndDate, _ = time.Parse("January 2, 2006", m[1])
		}
		if r.Status(now) != common.RewardExpired {
			out = append(out, r)
		}
	}
	return out
}

func ParseTwitch(data twitchResponse, now time.Time) []common.Reward {
	out := make([]common.Reward, 0)
	for _, game := range data.Games {
		if !strings.Contains(strings.ToLower(game.Name), "minecraft") {
			continue
		}
		for _, campaign := range game.Rewards {
			if !strings.EqualFold(campaign.Status, "ACTIVE") || (!campaign.StartAt.IsZero() && now.Before(campaign.StartAt)) || (!campaign.EndAt.IsZero() && !now.Before(campaign.EndAt)) {
				continue
			}
			if len(campaign.Drops) == 0 {
				continue
			}
			paidRequirement := false
			for _, drop := range campaign.Drops {
				if drop.RequiredSubs > 0 {
					paidRequirement = true
				}
			}
			if paidRequirement {
				continue
			}
			text := strings.ToLower(campaign.Name + " " + campaign.Description)
			if !strings.Contains(text, "cape") || !strings.Contains(text, "java") || strings.Contains(text, "purchase required") || strings.Contains(text, "paid subscription") {
				continue
			}
			out = append(out, common.Reward{ID: "twitch:" + campaign.Name, Title: campaign.Name, Description: campaign.Description + " — Watch a Twitch campaign stream to earn this reward.", ImageURL: campaign.ImageURL, ClaimURL: campaign.DetailsURL, SourceURL: campaign.DetailsURL, Type: common.RewardCape, Provider: "minecraft-capes", Editions: []string{"java"}, StartDate: campaign.StartAt, EndDate: campaign.EndAt})
		}
	}
	return out
}

func isFree(text string) bool {
	if strings.Contains(text, "paid") || strings.Contains(text, "purchase") || strings.Contains(text, "sold separately") || strings.Contains(text, "pre-order") || strings.Contains(text, "preorder") {
		return false
	}
	return strings.Contains(text, "free") || strings.Contains(text, "watch") || strings.Contains(text, "log in") || strings.Contains(text, "log into") || strings.Contains(text, "redeem")
}

func isObtainable(text string) bool {
	return !(strings.Contains(text, "no longer available") || strings.Contains(text, "expired") || strings.Contains(text, "ended on") || strings.Contains(text, "has ended") || strings.Contains(text, "not obtainable"))
}

func clean(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(markup.ReplaceAllString(s, " "))), " ")
}

func Normalize(rewards []common.Reward, now time.Time) []common.Reward {
	out := make([]common.Reward, 0)
	positions := make(map[string]int)
	for _, r := range rewards {
		r.Type = common.RewardCape
		if r.Title == "" || r.ClaimURL == "" || !supportsJava(r) || r.Status(now) == common.RewardExpired {
			continue
		}
		key := strings.ToLower(strings.Join(strings.Fields(r.Title), " "))
		if i, exists := positions[key]; exists {
			if !strings.Contains(out[i].Description, r.Description) && r.Description != "" {
				out[i].Description += "\n\n" + r.Description
			}
			if r.SourceURL != "" && !strings.Contains(out[i].SourceURL, r.SourceURL) {
				out[i].SourceURL += "\n" + r.SourceURL
			}
			for _, edition := range r.Editions {
				found := false
				for _, existing := range out[i].Editions {
					if strings.EqualFold(existing, edition) {
						found = true
						break
					}
				}
				if !found {
					out[i].Editions = append(out[i].Editions, edition)
				}
			}
			if r.ImageURL != "" && out[i].ImageURL == "" {
				out[i].ImageURL = r.ImageURL
			}
			if out[i].EndDate.IsZero() || (!r.EndDate.IsZero() && r.EndDate.After(out[i].EndDate)) {
				out[i].EndDate = r.EndDate
			}
			continue
		}
		positions[key] = len(out)
		r.ID = "cape:" + key
		r.Provider = "minecraft-capes"
		out = append(out, r)
	}
	return out
}

func supportsJava(r common.Reward) bool {
	for _, edition := range r.Editions {
		if strings.EqualFold(strings.TrimSpace(edition), "java") {
			return true
		}
	}
	return false
}
