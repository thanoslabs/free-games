package common

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RedditPost is the small public post shape shared by optional community
// discovery. These reports remain labeled as community supplied data.
type RedditPost struct {
	Title     string
	Text      string
	URL       string
	Thumbnail string
}

func SearchReddit(subreddit, query string) ([]RedditPost, error) {
	u := "https://www.reddit.com/r/" + url.PathEscape(subreddit) + "/search.json"
	params := url.Values{"q": {query}, "restrict_sr": {"1"}, "sort": {"new"}, "t": {"month"}, "limit": {"50"}}
	req, err := http.NewRequest(http.MethodGet, u+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "free-games/1.0 (public reward discovery; https://github.com/thanoslabs/free-games)")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Reddit search: HTTP %d", resp.StatusCode)
	}
	var data struct {
		Data struct {
			Children []struct {
				Data struct {
					Title     string `json:"title"`
					Text      string `json:"selftext"`
					Permalink string `json:"permalink"`
					Thumbnail string `json:"thumbnail"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	out := make([]RedditPost, 0, len(data.Data.Children))
	for _, child := range data.Data.Children {
		p := child.Data
		if strings.TrimSpace(p.Title) == "" {
			continue
		}
		out = append(out, RedditPost{Title: p.Title, Text: p.Text, URL: "https://www.reddit.com" + p.Permalink, Thumbnail: p.Thumbnail})
	}
	return out, nil
}
