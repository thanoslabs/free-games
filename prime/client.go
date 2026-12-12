package prime

import (
 "encoding/json"
 "fmt"
 "net/http"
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

func Fetch(feedURL string) ([]common.Reward,error) {
 client := &http.Client{Timeout:30*time.Second}
 resp,err:=client.Get(feedURL)
 if err!=nil{return nil,err}
 defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("Prime feed: HTTP %d",resp.StatusCode)}
 var offers []Offer
 if err=json.NewDecoder(resp.Body).Decode(&offers);err!=nil{return nil,err}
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
