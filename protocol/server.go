// Package protocol provides a local-only cache protocol.
package protocol

import (
 "bufio"
 "encoding/json"
 "errors"
 "net"
 "time"

 "github.com/srikarreddy-dev/distcache/cache"
)

type Request struct {
 Op string `json:"op"`
 Key string `json:"key"`
 Value []byte `json:"value,omitempty"`
 TTLMillis int64 `json:"ttl_ms,omitempty"`
}
type Response struct {
 OK bool `json:"ok"`
 Found bool `json:"found,omitempty"`
 Value []byte `json:"value,omitempty"`
 Error string `json:"error,omitempty"`
}
const MaxLine = 65536

// Serve owns accepted connections, not the listener. Closing the listener stops accepts.
func Serve(listener net.Listener, c *cache.Cache, maxConnections int) error {
 if maxConnections < 1 { return errors.New("positive connection limit required") }
 slots := make(chan struct{}, maxConnections)
 for {
  conn, err := listener.Accept()
  if err != nil { return err }
  select {
  case slots <- struct{}{}:
   go func() { defer func(){<-slots}(); handle(conn,c) }()
  default: conn.Close()
  }
 }
}
func handle(conn net.Conn, c *cache.Cache) {
 defer conn.Close()
 scanner := bufio.NewScanner(conn)
 scanner.Buffer(make([]byte,4096), MaxLine)
 encoder := json.NewEncoder(conn)
 for {
  if conn.SetDeadline(time.Now().Add(5*time.Second)) != nil || !scanner.Scan() { return }
  var req Request
  response := Response{}
  if err := json.Unmarshal(scanner.Bytes(),&req); err != nil {
   response.Error = "invalid request"
  } else { response = execute(c,req) }
  if encoder.Encode(response) != nil { return }
 }
}
func execute(c *cache.Cache, r Request) Response {
 if r.Key == "" || len(r.Key)>1024 || len(r.Value)>32768 || r.TTLMillis<0 || r.TTLMillis>86400000 {
  return Response{Error:"invalid key, value or TTL"}
 }
 switch r.Op {
 case "set":
  if err:=c.Set(r.Key,r.Value,time.Duration(r.TTLMillis)*time.Millisecond); err!=nil { return Response{Error:err.Error()} }
  return Response{OK:true}
 case "get":
  v,ok:=c.Get(r.Key); return Response{OK:true,Found:ok,Value:v}
 case "delete": return Response{OK:true,Found:c.Delete(r.Key)}
 default: return Response{Error:"unknown operation"}
 }
}
