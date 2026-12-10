package shard
import (
 "crypto/sha256"
 "encoding/binary"
 "errors"
 "sort"
 "strconv"
 "time"
 "github.com/srikarreddy-dev/distcache/cache"
)
type point struct {hash uint64; node string}
type Ring struct {points []point}
func hash(s string)uint64{h:=sha256.Sum256([]byte(s));return binary.BigEndian.Uint64(h[:8])}
func NewRing(nodes []string, replicas int)(*Ring,error){
 if len(nodes)==0||len(nodes)>1000||replicas<1||replicas>256{return nil,errors.New("invalid ring size")}
 seen:=map[string]bool{}
 r:=&Ring{}
 for _,n:=range nodes{
  if n==""||seen[n]{return nil,errors.New("empty or duplicate node")}
  seen[n]=true
  for i:=0;i<replicas;i++{r.points=append(r.points,point{hash(n+"\x00"+strconv.Itoa(i)),n})}
 }
 sort.Slice(r.points,func(i,j int)bool{a,b:=r.points[i],r.points[j];if a.hash!=b.hash{return a.hash<b.hash};return a.node<b.node})
 return r,nil
}
func(r *Ring) Route(key string)string{
 h:=hash(key);i:=sort.Search(len(r.points),func(i int)bool{return r.points[i].hash>=h})
 if i==len(r.points){i=0};return r.points[i].node
}
type Sharded struct{ring *Ring; nodes map[string]*cache.Cache}
func New(nodes []string,replicas,capacity int)(*Sharded,error){
 r,err:=NewRing(nodes,replicas);if err!=nil{return nil,err}
 s:=&Sharded{ring:r,nodes:map[string]*cache.Cache{}}
 for _,n:=range nodes{c,err:=cache.New(capacity);if err!=nil{return nil,err};s.nodes[n]=c}
 return s,nil
}
func(s *Sharded)Set(k string,v []byte,ttl time.Duration)error{return s.nodes[s.ring.Route(k)].Set(k,v,ttl)}
func(s *Sharded)Get(k string)([]byte,bool){return s.nodes[s.ring.Route(k)].Get(k)}
func(s *Sharded)Delete(k string)bool{return s.nodes[s.ring.Route(k)].Delete(k)}
