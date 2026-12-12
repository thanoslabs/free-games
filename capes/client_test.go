package capes
import (
 "testing"
 "time"
 "github.com/gravityctl/free-games/common"
)
func TestNormalize(t *testing.T){
 rewards:=[]common.Reward{
 {Title:"Hero Cape",ClaimURL:"https://example.com",Editions:[]string{"Java"}},
 {Title:"hero cape",ClaimURL:"https://example.com",Editions:[]string{"Bedrock"}},
 {Title:"Other",ClaimURL:"https://example.com",Editions:[]string{"Dungeons"}},
 }
 if got:=Normalize(rewards,time.Now());len(got)!=1{t.Fatalf("got %d rewards",len(got))}
}
