package protocol
import("bufio";"encoding/json";"errors";"net";"time")
// Call performs one bounded loopback TCP request. No retries or TLS.
func Call(address string, request Request)(Response,error){
 host,_,err:=net.SplitHostPort(address);if err!=nil{return Response{},err}
 ip:=net.ParseIP(host);if ip==nil||!ip.IsLoopback(){return Response{},errors.New("only numeric loopback addresses supported")}
 raw,err:=json.Marshal(request);if err!=nil{return Response{},err}
 if len(raw)>=MaxLine{return Response{},errors.New("request too large")}
 conn,err:=net.DialTimeout("tcp",address,time.Second);if err!=nil{return Response{},err};defer conn.Close()
 if err=conn.SetDeadline(time.Now().Add(2*time.Second));err!=nil{return Response{},err}
 if _,err=conn.Write(append(raw,'\n'));err!=nil{return Response{},err}
 scanner:=bufio.NewScanner(conn);scanner.Buffer(make([]byte,4096),MaxLine)
 if !scanner.Scan(){if err=scanner.Err();err!=nil{return Response{},err};return Response{},errors.New("missing response")}
 var response Response
 err=json.Unmarshal(scanner.Bytes(),&response);return response,err
}
