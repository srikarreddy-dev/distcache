package main
import (
 "log"
 "net"
 "github.com/srikarreddy-dev/distcache/cache"
 "github.com/srikarreddy-dev/distcache/protocol"
)
func main(){
 c,_:=cache.New(1024)
 l,err:=net.Listen("tcp","127.0.0.1:7379");if err!=nil{log.Fatal(err)}
 defer l.Close()
 log.Fatal(protocol.Serve(l,c,32))
}
