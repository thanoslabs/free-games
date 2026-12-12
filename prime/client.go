package prime

import (
 "encoding/json"
	"encoding/xml"
 "fmt"
	"io"
 "net/http"
	"net/url"
	"regexp"
 "strings"
 "time"

 "github.com/gravityctl/free-games/common"
)

// Offer is the normalized input from a Prime catalog feed.
type Offer struct {
 ID string
 Title string
 Platform string
 URL string
 ImageURL string
 StartDate time.Time
 EndDate time.Time
}

// PublicFeedURL is the unauthenticated Amazon Games feed published by
// LootScraper. Amazon does not expose an unauthenticated catalog API. The
// feed is community maintained, so callers can override it when they run
// their own feed or a fixture.
const PublicFeedURL = "https://feed.eikowagenknecht.com/lootscraper_amazon_game.xml"

type rss struct { Items []rssItem `xml:"channel>item"` }
type rssItem struct {
	GUID string `xml:"guid"`
	Title string `xml:"title"`
	Link string `xml:"link"`
	Description string `xml:"description"`
	Content string `xml:"encoded"`
	PubDate string `xml:"pubDate"`
}

var htmlTag = regexp.MustCompile(`<[^>]*>`)
var imageURL = regexp.MustCompile(`(?i)<img[^>]+src=["']([^"']+)["']`)
var platformPattern = regexp.MustCompile(`(?i)\b(epic games store|epic|gog(?:\.com)?|amazon games|amazon luna|luna|legacy games|itch\.io|steam)\b`)

// ParseRSS converts a public Amazon games RSS document into the normalized
// offer shape. Feed HTML is reduced to plain text before parsing.
func ParseRSS(r io.Reader) ([]Offer, error) {
	var doc rss
	if err := xml.NewDecoder(r).Decode(&doc); err != nil { return nil, err }
	offers := make([]Offer, 0, len(doc.Items))
	for _, item := range doc.Items {
		title := cleanText(item.Title)
		link := strings.TrimSpace(item.Link)
		if title == "" || link == "" { continue }
		body := item.Content
		if body == "" { body = item.Description }
		plain := cleanText(body)
		platform := ""
		if match := platformPattern.FindStringSubmatch(plain); len(match) > 1 {
			platform = normalizePlatform(match[1])
		}
		img := ""
		if match := imageURL.FindStringSubmatch(body); len(match) > 1 { img = match[1] }
		id := strings.TrimSpace(item.GUID)
		if id == "" { id = link }
		var end time.Time
		for _, candidate := range []string{plain, item.PubDate} {
			if t := dateFromText(candidate); !t.IsZero() { end = t; break }
		}
		offers = append(offers, Offer{ID: id, Title: title, Platform: platform, URL: link, ImageURL: img, EndDate: end})
	}
	return offers, nil
}

func cleanText(s string) string {
	s = htmlTag.ReplaceAllString(s, " ")
	s = strings.NewReplacer("&amp;", "&", "&quot;", "\"", "&#39;", "'", "&nbsp;", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func normalizePlatform(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(s, "epic"): return "epic"
	case strings.Contains(s, "gog"): return "gog"
	case strings.Contains(s, "luna"): return "luna"
	case strings.Contains(s, "amazon"): return "amazon"
	case strings.Contains(s, "itch"): return "itch.io"
	case strings.Contains(s, "steam"): return "steam"
	case strings.Contains(s, "legacy"): return "legacy"
	default: return ""
	}
}

func dateFromText(s string) time.Time {
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC3339, "January 2, 2006", "Jan 2, 2006"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil { return t }
	}
	return time.Time{}
}

func Fetch(feedURL string) ([]common.Reward,error) {
	if strings.TrimSpace(feedURL) == "" { feedURL = PublicFeedURL }
 client := &http.Client{Timeout:30*time.Second}
	u,err:=url.Parse(feedURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") { return nil, fmt.Errorf("invalid Prime feed URL") }
	req,err:=http.NewRequest(http.MethodGet, feedURL, nil)
	if err != nil { return nil, err }
	req.Header.Set("User-Agent", "free-games/1.0 (+https://github.com/thanoslabs/free-games)")
	resp,err:=client.Do(req)
 if err!=nil{return nil,err}
 defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("Prime feed: HTTP %d",resp.StatusCode)}
	var offers []Offer
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "json") {
		if err=json.NewDecoder(resp.Body).Decode(&offers);err!=nil{return nil,err}
	} else {
		if offers,err=ParseRSS(resp.Body);err!=nil{return nil,err}
	}
 return Normalize(offers,time.Now()),nil
}

func Normalize(offers []Offer,now time.Time) []common.Reward {
 out:=make([]common.Reward,0)
 for _,o:=range offers {
  if o.ID=="" || o.Title=="" || o.URL=="" {continue}
  r:=common.Reward{ID:"prime:"+o.ID,Title:o.Title,Provider:"prime-gaming",Type:common.RewardGame,Platform:strings.ToLower(strings.TrimSpace(o.Platform)),ClaimURL:o.URL,ImageURL:o.ImageURL,StartDate:o.StartDate,EndDate:o.EndDate,RequiresMembership:true}
  if r.Status(now)!=common.RewardExpired {out=append(out,r)}
 }
 return out
}

func FilterPlatforms(rewards []common.Reward, platforms string) []common.Reward {
 if strings.TrimSpace(platforms)=="" {platforms="epic"}
 allowed:=map[string]bool{}
 for _,p:=range strings.Split(platforms,","){allowed[strings.ToLower(strings.TrimSpace(p))]=true}
 out:=make([]common.Reward,0)
 for _,r:=range rewards {if allowed["all"]||allowed[r.Platform]{out=append(out,r)}}
 return out
}
