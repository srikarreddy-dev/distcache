package protocol

import (
 "encoding/json"
 "net"
 "testing"
 "time"
 "github.com/srikarreddy-dev/distcache/cache"
)
func TestLoopback(t *testing.T) {
 c,_:=cache.New(4)
 l,err:=net.Listen("tcp","127.0.0.1:0"); if err!=nil { t.Fatal(err) }
 done:=make(chan error,1); go func(){done<-Serve(l,c,2)}()
 defer func(){l.Close(); <-done}()
 conn,err:=net.DialTimeout("tcp",l.Addr().String(),time.Second); if err!=nil {t.Fatal(err)}
 defer conn.Close()
 conn.SetDeadline(time.Now().Add(2*time.Second))
 enc,dec:=json.NewEncoder(conn),json.NewDecoder(conn)
 send:=func(r Request) Response {t.Helper(); if err:=enc.Encode(r);err!=nil{t.Fatal(err)};var result Response;if err:=dec.Decode(&result);err!=nil{t.Fatal(err)};return result}
 if !send(Request{Op:"set",Key:"a",Value:[]byte("hello")}).OK {t.Fatal("set")}
 got:=send(Request{Op:"get",Key:"a"}); if !got.Found||string(got.Value)!="hello"{t.Fatal(got)}
 if !send(Request{Op:"delete",Key:"a"}).Found {t.Fatal("delete")}
 if send(Request{Op:"get",Key:"a"}).Found {t.Fatal("still present")}
 if send(Request{Op:"invalid",Key:"a"}).OK {t.Fatal("invalid op")}
}
