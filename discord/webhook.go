package discord

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gravityctl/free-games/common"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"

type webhookPayload struct {
	Content string  `json:"content,omitempty"`
	Embeds  []embed `json:"embeds,omitempty"`
}

type embed struct {
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`
	URL         string       `json:"url,omitempty"`
	Color       int          `json:"color"`
	Image       *embedImage  `json:"image,omitempty"`
	Fields      []embedField `json:"fields,omitempty"`
	Footer      *embedFooter `json:"footer,omitempty"`
}

type embedImage struct {
	URL string `json:"url"`
}

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

type embedFooter struct {
	Text string `json:"text"`
}

const (
	colorEpic      = 0x0078f2
	colorSteam     = 0x1b2838
	colorTwitch    = 0x9146ff
	colorPrime     = 0x232f3e
	colorValorant  = 0xff4655
	colorMinecraft = 0x62a93b
	maxEmbeds      = 10 // Discord max embeds per message
)

// EmojiFor returns the emoji for a provider, using custom emoji if configured.
func EmojiFor(provider, customEmoji string) string {
	if customEmoji != "" {
		return customEmoji
	}
	switch provider {
	case "epic":
		return "🔶"
	case "steam":
		return "🎲"
	case "twitch":
		return "🟣"
	default:
		return "🎮"
	}
}

// Send delivers a Discord notification for the given games to a single webhook URL.
// customEmojis maps provider -> emoji string (e.g. "epic" -> "<:epic:123456>")
// redirectBase is optional base URL for desktop-app redirects (e.g. "https://redirect.example.com")
func Send(webhookURL string, games []common.Game, customEmojis map[string]string, redirectBase string) error {
	if webhookURL == "" || len(games) == 0 {
		return nil
	}
	for i := 0; i < len(games); i += maxEmbeds {
		end := i + maxEmbeds
		if end > len(games) {
			end = len(games)
		}
		if err := sendBatch(webhookURL, games[i:end], customEmojis, redirectBase); err != nil {
			return err
		}
	}
	return nil
}

// SendAll delivers a Discord notification to multiple webhook URLs.
// Each URL receives the same game list. Errors are logged per-URL but do not
// stop delivery to remaining URLs. It returns the number of webhooks that
// accepted the message, so callers can avoid marking games as notified when
// nothing was actually delivered.
func SendAll(webhookURLs []string, games []common.Game, customEmojis map[string]string, redirectBase string) int {
	if len(games) == 0 || len(webhookURLs) == 0 {
		return 0
	}
	delivered := 0
	for _, url := range webhookURLs {
		if err := Send(url, games, customEmojis, redirectBase); err != nil {
			log.Printf("[discord] webhook delivery failed for %s: %v", stripWebhookToken(url), err)
			continue
		}
		delivered++
	}
	return delivered
}

// stripWebhookToken returns the webhook URL with its token portion redacted for logging.
func stripWebhookToken(rawURL string) string {
	parts := strings.Split(rawURL, "/")
	if len(parts) < 2 {
		return rawURL
	}
	// Replace the last two path segments (webhook ID and token) with "***"
	n := len(parts)
	return strings.Join(append(parts[:n-2], "***", "***"), "/")
}

func sendBatch(webhookURL string, games []common.Game, customEmojis map[string]string, redirectBase string) error {
	var embs []embed
	for _, game := range games {
		embs = append(embs, buildEmbed(game, customEmojis, redirectBase))
	}
	status, err := postWebhook(webhookURL, webhookPayload{Embeds: embs})
	if err == nil {
		return nil
	}
	if status == http.StatusBadRequest || status == http.StatusRequestEntityTooLarge {
		fallbackStatus, fallbackErr := postWebhook(webhookURL, webhookPayload{Content: textualFallback(games)})
		if fallbackErr == nil {
			return nil
		}
		return fmt.Errorf("embed rejected (%d); text fallback failed (%d): %w", status, fallbackStatus, fallbackErr)
	}
	return err
}

func buildEmbed(game common.Game, customEmojis map[string]string, redirectBase string) embed {
	e := embed{Title: game.Title, Description: truncate(game.Description, 350), Color: providerColor(game.Provider), URL: game.URL, Footer: &embedFooter{Text: "Free Games"}}
	e.Fields = append(e.Fields, embedField{Name: "Provider", Value: EmojiFor(game.Provider, customEmojis[game.Provider]) + " " + providerName(game.Provider), Inline: true})
	if game.Code != "" {
		e.Fields = append(e.Fields, embedField{Name: "Redemption code", Value: "**`" + game.Code + "`**"})
	}
	if game.Platform != "" {
		e.Fields = append(e.Fields, embedField{Name: "Platform", Value: game.Platform, Inline: true})
	}
	if game.Membership {
		e.Fields = append(e.Fields, embedField{Name: "Access", Value: "Prime membership required", Inline: true})
	}
	if game.Instructions != "" {
		e.Fields = append(e.Fields, embedField{Name: "How to claim", Value: truncate(game.Instructions, 900)})
	}
	if game.SourceURL != "" {
		links := strings.Fields(game.SourceURL)
		values := make([]string, 0, len(links))
		for i, link := range links {
			values = append(values, fmt.Sprintf("[Source %d](%s)", i+1, link))
		}
		e.Fields = append(e.Fields, embedField{Name: "Source", Value: strings.Join(values, " · ")})
	}
	if game.Publisher != "" {
		e.Fields = append(e.Fields, embedField{Name: "Publisher", Value: game.Publisher, Inline: true})
	}
	if game.OriginalPrice != "" {
		e.Fields = append(e.Fields, embedField{Name: "Original price", Value: game.OriginalPrice, Inline: true})
	}
	if redirectBase != "" {
		if link := buildRedirectURL(redirectBase, game); link != "" {
			e.Fields = append(e.Fields, embedField{Name: "Open in App", Value: "[Open in App](" + link + ")", Inline: true})
		}
	}
	if !game.StartDate.IsZero() {
		e.Fields = append(e.Fields, embedField{Name: "Start date", Value: game.StartDate.Format("Jan 2, 2006"), Inline: true})
	}
	if !game.EndDate.IsZero() {
		e.Fields = append(e.Fields, embedField{Name: "End date", Value: game.EndDate.Format("Jan 2, 2006"), Inline: true})
	}
	if game.ImageURL != "" {
		e.Image = &embedImage{URL: game.ImageURL}
	}
	return e
}

func providerColor(provider string) int {
	switch provider {
	case "steam":
		return colorSteam
	case "twitch", "twitch-drops":
		return colorTwitch
	case "prime-gaming":
		return colorPrime
	case "valorant-codes":
		return colorValorant
	case "minecraft-capes":
		return colorMinecraft
	default:
		return colorEpic
	}
}

func providerName(provider string) string {
	switch provider {
	case "prime-gaming":
		return "Prime Gaming"
	case "valorant-codes":
		return "VALORANT"
	case "minecraft-capes":
		return "Minecraft Capes"
	case "twitch-drops":
		return "Twitch Drops"
	default:
		return strings.Title(provider)
	}
}

func textualFallback(games []common.Game) string {
	lines := make([]string, 0, len(games))
	for _, game := range games {
		line := "• **" + game.Title + "**"
		if game.Code != "" {
			line += "\nCode: `" + game.Code + "`"
		}
		if game.Instructions != "" {
			line += "\nHow to claim: " + game.Instructions
		}
		if game.URL != "" {
			line += "\nClaim: " + game.URL
		}
		if game.SourceURL != "" {
			line += "\nSource: " + strings.Fields(game.SourceURL)[0]
		}
		lines = append(lines, line)
	}
	return truncate(strings.Join(lines, "\n\n"), 1900)
}

func postWebhook(webhookURL string, payload webhookPayload) (int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal payload: %w", err)
	}
	req, err := http.NewRequest("POST", webhookURL, bytes.NewBuffer(body))
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return 0, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 204 {
		return resp.StatusCode, fmt.Errorf("webhook returned status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// buildRedirectURL constructs an HTTPS redirect URL for a game's desktop app.
// Returns empty string if slug extraction fails or redirectBase is not set.
func buildRedirectURL(redirectBase string, game common.Game) string {
	slug := ""
	switch game.Provider {
	case "epic":
		slug = epicSlug(game.URL)
	case "steam":
		slug = steamAppID(game.URL)
	case "twitch":
		slug = twitchSlug(game.URL)
	}
	if slug == "" {
		return ""
	}
	base := strings.TrimSuffix(redirectBase, "/")
	return fmt.Sprintf("%s/%s/%s", base, game.Provider, slug)
}

// Matches product pages in any locale. Bundle pages are deliberately excluded:
// the launcher has no equivalent deep link, so those fall back to the web URL.
var epicSlugRe = regexp.MustCompile(`store\.epicgames\.com/[^/]+/p/([^/?#\s]+)`)
var steamAppRe = regexp.MustCompile(`store\.steampowered\.com/app/(\d+)`)

func epicSlug(webURL string) string {
	m := epicSlugRe.FindStringSubmatch(webURL)
	if len(m) >= 2 {
		return m[1]
	}
	return ""
}

func steamAppID(webURL string) string {
	m := steamAppRe.FindStringSubmatch(webURL)
	if len(m) >= 2 {
		return m[1]
	}
	return ""
}

func twitchSlug(webURL string) string {
	u, err := url.Parse(webURL)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Path, "/")
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max-3]) + "..."
}
