// Package cluster is a local primary/backup experiment, not a consensus protocol.
package cluster
import("errors";"sort";"time";"sync/atomic";"github.com/srikarreddy-dev/distcache/protocol";"github.com/srikarreddy-dev/distcache/shard")
type Cluster struct{ring *shard.Ring; addresses map[string]string; names []string; attempts,failures atomic.Uint64; diagnostics *Diagnostics}
type WriteResult struct{Primary string; Backup string; PrimaryOK bool; BackupOK bool}
type Stats struct{Attempts uint64; Failures uint64}
func New(addresses map[string]string)(*Cluster,error){
 if len(addresses)<2||len(addresses)>64{return nil,errors.New("2..64 nodes required")}
 c:=&Cluster{addresses:map[string]string{}}
 seen:=map[string]bool{}
 for name,address:=range addresses{if address==""||seen[address]{return nil,errors.New("empty or duplicate address")};seen[address]=true;c.names=append(c.names,name);c.addresses[name]=address}
 sort.Strings(c.names)
 c.diagnostics=newDiagnostics(c.names)
 r,err:=shard.NewRing(c.names,128);if err!=nil{return nil,err};c.ring=r;return c,nil
}
func(c *Cluster) owners(key string)(string,string){
 p:=c.ring.Route(key);i:=sort.SearchStrings(c.names,p);return p,c.names[(i+1)%len(c.names)]
}
func(c *Cluster) call(node string,r protocol.Request)(protocol.Response,error){
 c.attempts.Add(1)
 response,err:=protocol.Call(c.addresses[node],r)
 if err==nil&&!response.OK{err=errors.New(response.Error)}
 if err!=nil{c.failures.Add(1)}
 c.diagnostics.recordOutcome(node,err!=nil,r.Op=="get",response.Found)
 return response,err
}
// Set returns separate acknowledgements. A failed backup never implies primary rollback.
func(c *Cluster) Set(key string,value []byte,ttl time.Duration)(WriteResult,error){
 if key==""||ttl<0||ttl>24*time.Hour||ttl%time.Millisecond!=0{return WriteResult{},errors.New("invalid key or TTL")}
 p,b:=c.owners(key);r:=WriteResult{Primary:p,Backup:b}
 req:=protocol.Request{Op:"set",Key:key,Value:value,TTLMillis:ttl.Milliseconds()}
 _,err:=c.call(p,req);if err!=nil{return r,err};r.PrimaryOK=true
 _,err=c.call(b,req);r.BackupOK=err==nil;return r,err
}
// Get is primary-only. Backup reads are explicit because they can be stale.
func(c *Cluster) Get(key string,backup bool)([]byte,bool,error){
 p,b:=c.owners(key);if backup{p=b}
 r,err:=c.call(p,protocol.Request{Op:"get",Key:key});return r.Value,r.Found,err
}
func(c *Cluster) Stats()Stats{return Stats{c.attempts.Load(),c.failures.Load()}}
