package valorant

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
	BeebomURL  = "https://beebom.com/how-redeem-valorant-codes-gift-cards/"
	DexertoURL = "https://www.dexerto.com/valorant/valorant-codes-3208484/"
	RedeemURL  = "https://redeem.playvalorant.com/"
)

type Offer struct {
	Code       string
	Title      string
	SourceURL  string
	Region     string
	RewardType string
	ImageURL   string
	Verified   bool
	Free       bool
	StartDate  time.Time
	EndDate    time.Time
}

var (
	codePattern    = regexp.MustCompile(`(?i)\b[A-Z0-9]{2,}(?:-[A-Z0-9]{2,})+\b`)
	activeLi       = regexp.MustCompile(`(?is)<li\b[^>]*>(.*?)</li>`)
	activeRow      = regexp.MustCompile(`(?is)<tr\b[^>]*>(.*?)</tr>`)
	cell           = regexp.MustCompile(`(?is)<t[dh]\b[^>]*>(.*?)</t[dh]>`)
	tags           = regexp.MustCompile(`(?s)<[^>]*>`)
	image          = regexp.MustCompile(`(?is)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)`)
	expiredHeading = regexp.MustCompile(`(?is)<h[1-6]\b[^>]*>[^<]*(?:expired|inactive|no longer working)[^<]*</h[1-6]>`)
)

// FetchLive discovers public codes listed as active by Beebom or Dexerto.
// Each site is independent: one available source is enough to return results.
func FetchLive(includeCommunity bool) ([]common.Reward, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	var offers []Offer
	var errs []string
	for _, source := range []string{BeebomURL, DexertoURL} {
		req, err := http.NewRequest(http.MethodGet, source, nil)
		if err == nil {
			req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; free-games/1.0; +https://github.com/thanoslabs/free-games)")
			var resp *http.Response
			resp, err = client.Do(req)
			if err == nil {
				if resp.StatusCode == http.StatusOK {
					var found []Offer
					found, err = ParseArticle(source, resp.Body)
					offers = append(offers, found...)
				} else {
					err = fmt.Errorf("HTTP %d", resp.StatusCode)
				}
				resp.Body.Close()
			}
		}
		if err != nil {
			errs = append(errs, source+": "+err.Error())
		}
	}
	if includeCommunity {
		posts, err := common.SearchReddit("VALORANT", "code OR codes")
		if err == nil {
			offers = append(offers, communityOffers(posts)...)
		}
	}
	if len(offers) == 0 && len(errs) == 2 {
		return nil, fmt.Errorf("VALORANT sources unavailable: %s", strings.Join(errs, "; "))
	}
	return Normalize(offers, time.Now(), true), nil
}

func communityOffers(posts []common.RedditPost) []Offer {
	out := make([]Offer, 0)
	for _, post := range posts {
		text := post.Title + " " + post.Text
		for _, code := range codePattern.FindAllString(text, -1) {
			out = append(out, Offer{Code: strings.ToUpper(code), Title: post.Title, RewardType: "Community-reported VALORANT reward", SourceURL: post.URL, ImageURL: post.Thumbnail, Free: true, Verified: false})
		}
	}
	return out
}

// ParseArticle reads only the article's active-code section. It deliberately
// does not inspect redemption endpoints or infer expiry from date text.
func ParseArticle(sourceURL string, reader io.Reader) ([]Offer, error) {
	data, err := io.ReadAll(io.LimitReader(reader, 8<<20))
	if err != nil {
		return nil, err
	}
	content := string(data)
	if match := expiredHeading.FindStringIndex(content); match != nil {
		content = content[:match[0]]
	}
	artwork := ""
	if m := image.FindStringSubmatch(content); len(m) > 1 {
		artwork = html.UnescapeString(m[1])
	}
	items := activeLi.FindAllStringSubmatch(content, -1)
	for _, row := range activeRow.FindAllStringSubmatch(content, -1) {
		items = append(items, []string{row[0], row[1]})
	}
	out := make([]Offer, 0)
	seen := make(map[string]bool)
	for _, item := range items {
		plain := strings.Join(strings.Fields(html.UnescapeString(tags.ReplaceAllString(item[1], " "))), " ")
		codes := codePattern.FindAllString(plain, -1)
		for _, code := range codes {
			code = strings.ToUpper(code)
			if seen[code] {
				continue
			}
			seen[code] = true
			reward := ""
			if i := strings.Index(plain, ":"); i >= 0 && i+1 < len(plain) {
				reward = strings.TrimSpace(plain[i+1:])
			}
			if reward == "" {
				reward = "Free VALORANT reward"
			}
			out = append(out, Offer{Code: code, Title: reward + " — " + code, SourceURL: sourceURL, RewardType: reward, ImageURL: artwork, Free: true, Verified: true})
		}
	}
	return out, nil
}

func Fetch(feedURL string, includeUnverified bool) ([]common.Reward, error) {
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(feedURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("VALORANT feed: HTTP %d", resp.StatusCode)
	}
	var offers []Offer
	if err = json.NewDecoder(resp.Body).Decode(&offers); err != nil {
		return nil, err
	}
	return Normalize(offers, time.Now(), includeUnverified), nil
}

func Normalize(offers []Offer, now time.Time, includeUnverified bool) []common.Reward {
	out := make([]common.Reward, 0)
	seen := make(map[string]bool)
	for _, offer := range offers {
		code := strings.ToUpper(strings.TrimSpace(offer.Code))
		if !offer.Free || (!offer.Verified && !includeUnverified) || !codePattern.MatchString(code) || offer.SourceURL == "" || seen[code] {
			continue
		}
		reward := strings.TrimSpace(offer.RewardType)
		if reward == "" {
			reward = "Free VALORANT reward"
		}
		item := common.Reward{ID: "valorant:" + code, Code: code, Title: strings.TrimSpace(offer.Title), Description: reward, ImageURL: offer.ImageURL, SourceURL: offer.SourceURL, ClaimURL: RedeemURL, Type: common.RewardType("code"), Provider: "valorant-codes", Requirements: "Redeem at redeem.playvalorant.com. Listed by a public source; redemption is not checked."}
		if item.Title == "" {
			item.Title = reward + " — " + code
		}
		if !offer.Verified {
			item.Description += " (community-reported)"
		}
		seen[code] = true
		out = append(out, item)
	}
	return out
}
