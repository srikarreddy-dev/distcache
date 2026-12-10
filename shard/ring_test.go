package shard
import("testing";"strconv")
func TestStableAndLimitedRemapping(t *testing.T){
 a,_:=NewRing([]string{"a","b","c"},128)
 b,_:=NewRing([]string{"c","b","a"},128)
 expanded,_:=NewRing([]string{"a","b","c","d"},128)
 moved:=0
 for i:=0;i<10000;i++{k:=strconv.Itoa(i);old:=a.Route(k);if old!=b.Route(k){t.Fatal("order changed routing")};if next:=expanded.Route(k);next!=old{moved++;if next!="d"{t.Fatal("unnecessary remap")}}}
 if moved<1000||moved>4000{t.Fatal("unexpected remap",moved)}
 s,err:=New([]string{"a","b"},64,10);if err!=nil{t.Fatal(err)}
 if err=s.Set("key",[]byte("value"),0);err!=nil{t.Fatal(err)}
 v,ok:=s.Get("key");if !ok||string(v)!="value"||!s.Delete("key"){t.Fatal("routing")}
}
