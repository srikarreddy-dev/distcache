package cluster
import("net";"testing";"fmt";"github.com/srikarreddy-dev/distcache/cache";"github.com/srikarreddy-dev/distcache/protocol")
func node(t *testing.T)(net.Listener,string){
 t.Helper();c,_:=cache.New(100);l,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil{t.Fatal(err)}
 done:=make(chan error,1);go func(){done<-protocol.Serve(l,c,16)}()
 t.Cleanup(func(){l.Close();<-done});return l,l.Addr().String()
}
func TestReplicationAndPartialFailure(t *testing.T){
 la,a:=node(t);lb,b:=node(t)
 c,err:=New(map[string]string{"a":a,"b":b});if err!=nil{t.Fatal(err)}
 r,err:=c.Set("test",[]byte("v"),0);if err!=nil||!r.PrimaryOK||!r.BackupOK{t.Fatal(r,err)}
 for _,backup:=range []bool{false,true}{v,ok,err:=c.Get("test",backup);if err!=nil||!ok||string(v)!="v"{t.Fatal(v,ok,err)}}
 missingPrimary,_:=c.owners("missing-key")
 if _,found,err:=c.Get("missing-key",false);err!=nil||found{t.Fatal(found,err)}
 if c.ReadStats()[missingPrimary].Misses!=1{t.Fatal(c.ReadStats())}
 if r.Backup=="a"{la.Close()}else{lb.Close()}
 r,err=c.Set("test",[]byte("new"),0);if err==nil||!r.PrimaryOK||r.BackupOK{t.Fatal(r,err)}
 v,ok,err:=c.Get("test",false);if err!=nil||!ok||string(v)!="new"{t.Fatal(v,ok,err)}
 if c.Stats().Failures!=1{t.Fatal(c.Stats())}
 reads:=c.ReadStats()
 if reads[r.Primary].Hits!=2||reads[r.Backup].Hits!=1{t.Fatal(reads)}
 if _,found,err:=c.Get("test",true);err==nil||found{t.Fatal("failed backup read not detected")}
 if c.ReadStats()[r.Backup].Failures!=1||c.ReadStats()[r.Backup].Misses!=reads[r.Backup].Misses{t.Fatal(c.ReadStats())}
 // Confirm the still-live primary remains readable.
 if _,found,err:=c.Get("test",false);err!=nil||!found{t.Fatal(found,err)}
 delete(reads,r.Primary)
 if len(c.ReadStats())!=2{t.Fatal("snapshot changed live data")}
}
func TestRejectNonLoopback(t *testing.T){if _,err:=protocol.Call("192.0.2.1:80",protocol.Request{});err==nil{t.Fatal("allowed remote")}}
func BenchmarkReplicatedLoopback(b *testing.B){
 start:=func()(net.Listener,string){c,_:=cache.New(100);l,err:=net.Listen("tcp","127.0.0.1:0");if err!=nil{b.Fatal(err)};done:=make(chan error,1);go func(){done<-protocol.Serve(l,c,16)}();b.Cleanup(func(){l.Close();<-done});return l,l.Addr().String()}
 _,a:=start();_,d:=start();c,_:=New(map[string]string{"a":a,"b":d})
 b.ResetTimer()
 for i:=0;i<b.N;i++{if _,err:=c.Set(fmt.Sprint(i%100),[]byte("test"),0);err!=nil{b.Fatal(err)}}
}
