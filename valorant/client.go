package valorant

import (
 "encoding/json"
 "fmt"
 "net/http"
 "regexp"
 "strings"
 "time"
 "github.com/gravityctl/free-games/common"
)

type Offer struct {
 Code string
 Title string
 SourceURL string
 Region string
 RewardType string
 Verified bool
 Free bool
 StartDate time.Time
 EndDate time.Time
}

var codePattern=regexp.MustCompile("^[A-Z0-9-]{4,64}$")

func Fetch(feedURL string,includeUnverified bool) ([]common.Reward,error) {
 resp,err:=(&http.Client{Timeout:30*time.Second}).Get(feedURL)
 if err!=nil{return nil,err}
 defer resp.Body.Close()
 if resp.StatusCode!=http.StatusOK{return nil,fmt.Errorf("VALORANT feed: HTTP %d",resp.StatusCode)}
 var offers []Offer
 if err=json.NewDecoder(resp.Body).Decode(&offers);err!=nil{return nil,err}
 return Normalize(offers,time.Now(),includeUnverified),nil
}

func Normalize(offers []Offer,now time.Time,includeUnverified bool) []common.Reward {
 out:=make([]common.Reward,0)
 seen:=map[string]bool{}
 for _,o:=range offers {
  code:=strings.ToUpper(strings.TrimSpace(o.Code))
  if !o.Free || (!o.Verified&&!includeUnverified) || !codePattern.MatchString(code) || o.SourceURL=="" || seen[code]{continue}
  r:=common.Reward{ID:"valorant:"+code,Title:o.Title+" — "+code,Description:"Code: "+code+"; Region: "+o.Region+"; Reward: "+o.RewardType,SourceURL:o.SourceURL,ClaimURL:"https://redeem.playvalorant.com/",Type:common.RewardType("code"),Provider:"valorant-codes",StartDate:o.StartDate,EndDate:o.EndDate}
  if r.Status(now)==common.RewardExpired{continue}
  if !o.Verified{r.Description+="; Unverified"}
  seen[code]=true
  out=append(out,r)
 }
 return out
}
