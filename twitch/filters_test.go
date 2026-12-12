package twitch

import "testing"

func TestGameFilters(t *testing.T) {
 c := NewClient(nil, "", false).WithGameFilters("Minecraft, VALORANT", "123")
 if !c.matchesGame(Drop{GameDisplayName:"valorant"}) { t.Fatal("expected allowed game") }
 if c.matchesGame(Drop{GameDisplayName:"Minecraft",GameID:"123"}) { t.Fatal("deny must win") }
 if c.matchesGame(Drop{GameDisplayName:"Other"}) { t.Fatal("unexpected game") }
 if !c.WithGameFilters("","").matchesGame(Drop{GameDisplayName:"Other"}) { t.Fatal("empty allowlist should allow all") }
}
func TestCapeFilter(t *testing.T) {
 c := NewClient(nil,"",true)
 if c.isMinecraftDrop(Drop{GameDisplayName:"Minecraft",Rewards:[]Reward{{Name:"Sword"}}}) { t.Fatal("not a cape") }
 if !c.isMinecraftDrop(Drop{GameDisplayName:"Minecraft",Rewards:[]Reward{{Name:"Hero Cape"}}}) { t.Fatal("cape missing") }
}
