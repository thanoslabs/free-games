package main

import (
	"testing"

	"github.com/gravityctl/free-games/common"
)

func TestRewardGamesPreservesNotificationAndClaimMetadata(t *testing.T) {
	rewards := []common.Reward{{
		ID: "valorant:AABB-CCDD", Code: "AABB-CCDD", Title: "Player Card", Description: "Free card",
		ImageURL: "https://cdn.example/card.png", ClaimURL: "https://redeem.playvalorant.com/",
		SourceURL: "https://beebom.com/codes", Requirements: "Redeem at the Riot code page.",
		Type: common.RewardType("code"), Provider: "valorant-codes",
	}}
	games := rewardGames(rewards)
	if len(games) != 1 {
		t.Fatalf("got %d games", len(games))
	}
	got := games[0]
	if got.Code != "AABB-CCDD" || got.DedupeID != got.Code || !got.DedupeForever {
		t.Fatalf("notification identity was lost: %#v", got)
	}
	if got.ImageURL != rewards[0].ImageURL || got.SourceURL != rewards[0].SourceURL || got.Instructions != rewards[0].Requirements {
		t.Fatalf("claim metadata was lost: %#v", got)
	}
}
