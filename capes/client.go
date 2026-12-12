package capes

import (
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "time"
 "github.com/gravityctl/free-games/common"
)

func Fetch(feedURL string) ([]common.Reward,error) {
 resp,err:=(&http.Client{Timeout:30*time.Second}).Get(feedURL)
 if err!=nil{return nil,err}
 defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("cape feed: HTTP %d",resp.StatusCode)}
 var rewards []common.Reward
 if err=json.NewDecoder(resp.Body).Decode(&rewards);err!=nil{return nil,err}
 return Normalize(rewards,time.Now()),nil
}

func Normalize(rewards []common.Reward,now time.Time) []common.Reward {
 out:=make([]common.Reward,0)
 seen:=map[string]bool{}
 for _,r:=range rewards {
  r.Type=common.RewardCape
  if r.Title=="" || r.ClaimURL=="" || !r.SupportsMinecraftEdition() || r.Status(now)==common.RewardExpired {continue}
  key:=strings.ToLower(strings.Join(strings.Fields(r.Title)," "))
  if seen[key]{continue}
  seen[key]=true
  r.ID="cape:"+key
  r.Provider="minecraft-capes"
  out=append(out,r)
 }
 return out
}
