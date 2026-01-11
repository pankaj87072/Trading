
# FINAL FULL ALGO (FYERS SELECTION → ZERODHA EXECUTION)

## FILES
python/
  fyers_connection.py
  fyers_stock_selection.py
  order_sender.py
  zerodha_auth.py

go/
  zerodha_exec.go

config/
  zerodha.json

## TODAY TEST
1. python3 python/zerodha_auth.py → copy token → save in config/zerodha.json
2. go run go/zerodha_exec.go (TEST_MODE=true)
3. python3 python/fyers_stock_selection.py
   → when top 2 found, it calls order_sender.send(order)
   → Go prints API response

## TOMORROW PRODUCTION
- Set TEST_MODE = false in zerodha_exec.go
- Get fresh Zerodha token
- Run Go at 9:05
- Stock selection runs → sends 2 orders → Go fires exactly at 9:15:00.000
