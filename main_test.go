package main

import (
	"testing"
	"time"

	"github.com/gravityctl/free-games/common"
	"github.com/robfig/cron/v3"
)

func TestCronAcceptsFiveAndSixFieldSchedules(t *testing.T) {
	scheduler := newCron()
	for _, spec := range []string{"0 0 * * 4", "0 0 0 * * 4", "30 * * * * *", "@daily"} {
		if _, err := scheduler.AddFunc(spec, func() {}); err != nil {
			t.Errorf("AddFunc(%q): %v", spec, err)
		}
	}
}

func TestCronSixFieldScheduleHonorsSeconds(t *testing.T) {
	parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
	schedule, err := parser.Parse("30 * * * * *")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 12, 12, 0, 10, 0, time.UTC)
	want := time.Date(2026, 12, 12, 12, 0, 30, 0, time.UTC)
	if got := schedule.Next(start); !got.Equal(want) {
		t.Fatalf("next run = %s, want %s", got, want)
	}
}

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
