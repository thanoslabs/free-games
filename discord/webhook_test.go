package discord

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gravityctl/free-games/common"
)

func TestBuildEmbedCarriesRewardArtworkInstructionsAndCode(t *testing.T) {
	game := common.Game{Title: "Nightfall Card", Provider: "valorant-codes", Code: "CC-NEVER-SLEEP-AGAIN", URL: "https://redeem.playvalorant.com/", ImageURL: "https://cdn.example/card.png", Instructions: "Redeem on the Riot website.", SourceURL: "https://beebom.com/codes"}
	e := buildEmbed(game, nil, "")
	if e.Color != colorValorant || e.Image == nil || e.Image.URL != game.ImageURL {
		t.Fatalf("unexpected provider artwork/color: %#v", e)
	}
	if len(e.Fields) < 3 || e.Fields[1].Name != "Redemption code" || !strings.Contains(e.Fields[1].Value, game.Code) {
		t.Fatalf("code not prominent in embed: %#v", e.Fields)
	}
}

func TestSendFallsBackToTextWhenDiscordRejectsEmbed(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload webhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode request: %v", err)
		}
		calls++
		if calls == 1 {
			if len(payload.Embeds) != 1 {
				t.Errorf("first request had no embed: %#v", payload)
			}
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if payload.Content == "" || !strings.Contains(payload.Content, "CC-NEVER-SLEEP-AGAIN") || !strings.Contains(payload.Content, "redeem.playvalorant.com") {
			t.Errorf("fallback missing code/instructions: %#v", payload)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	game := common.Game{Title: "Nightfall Card", Provider: "valorant-codes", Code: "CC-NEVER-SLEEP-AGAIN", URL: "https://redeem.playvalorant.com/", Instructions: "Redeem on Riot.", SourceURL: "https://beebom.com/codes"}
	if err := Send(server.URL, []common.Game{game}, nil, ""); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("got %d requests, want embed plus fallback", calls)
	}
}
