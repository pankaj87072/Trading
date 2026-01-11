
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net"
    "net/http"
    "os"
    "time"
)

const TEST_MODE = true

type Order struct {
    Symbol    string `json:"symbol"`
    Exchange  string `json:"exchange"`
    Qty       int    `json:"qty"`
    Side      string `json:"side"`
    OrderType string `json:"order_type"`
    Product   string `json:"product"`
    SentAt    string `json:"sent_at"`
}

type Config struct {
    ApiKey string `json:"api_key"`
    Token  string `json:"access_token"`
}

func loadConfig() Config {
    b,_ := os.ReadFile("../config/zerodha.json")
    var c Config
    json.Unmarshal(b,&c)
    return c
}

func waitTill915(){
    if TEST_MODE{
        fmt.Println("TEST MODE: No wait")
        return
    }
    loc,_ := time.LoadLocation("Asia/Kolkata")
    t := time.Date(time.Now().Year(),time.Now().Month(),time.Now().Day(),
        9,15,0,0,loc)
    time.Sleep(time.Until(t.Add(-2*time.Millisecond)))
    for time.Now().Before(t){}
}

func place(o Order, cfg Config){
    url:="https://api.kite.trade/orders/regular"
    payload:=map[string]interface{}{
        "exchange":o.Exchange,
        "tradingsymbol":o.Symbol,
        "transaction_type":o.Side,
        "quantity":o.Qty,
        "order_type":o.OrderType,
        "product":o.Product,
    }
    b,_:=json.Marshal(payload)
    req,_:=http.NewRequest("POST",url,bytes.NewBuffer(b))
    req.Header.Set("X-Kite-Version","3")
    req.Header.Set("Authorization","token "+cfg.ApiKey+":"+cfg.Token)
    resp,err:=http.DefaultClient.Do(req)
    if err!=nil{panic(err)}
    defer resp.Body.Close()
    data,_:=io.ReadAll(resp.Body)
    fmt.Println("OrderResp:",string(data))
}

func main(){
    cfg:=loadConfig()
    ln,_:=net.Listen("tcp",":9009")
    fmt.Println("Go exec listening on 9009")
    conn,_:=ln.Accept()
    buf:=make([]byte,4096)
    n,_:=conn.Read(buf)
    var o Order
    json.Unmarshal(buf[:n],&o)
    fmt.Println("Got order:",o)
    waitTill915()
    place(o,cfg)
}
