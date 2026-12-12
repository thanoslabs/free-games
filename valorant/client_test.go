package valorant
import("testing";"time")
func TestNormalize(t *testing.T){
 offers:=[]Offer{
 {Code:"EXAMPLE-ONE",Title:"Card",SourceURL:"https://example.com",Free:true,Verified:true},
 {Code:"EXAMPLE-TWO",SourceURL:"https://example.com",Free:true},
 {Code:"EXAMPLE-THREE",SourceURL:"https://example.com",Verified:true},
 }
 if got:=Normalize(offers,time.Now(),false);len(got)!=1{t.Fatalf("got %d",len(got))}
}
