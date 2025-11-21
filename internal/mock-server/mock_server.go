package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

// minimal mock MT5 gateway: accepts simple JSON commands and replies
func main() {
	addr := ":7777"
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("mock mt5 listening %s\n", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var req map[string]interface{}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			// send error
			resp := map[string]interface{}{"ERROR_ID": 1, "ERROR_DESCRIPTION": "bad json"}
			send(conn, resp)
			continue
		}
		switch req["MSG"] {
		case "QUOTE":
			sym := fmt.Sprintf("%v", req["SYMBOL"])
			resp := map[string]interface{}{
				"MSG":    "QUOTE",
				"SYMBOL": sym,
				"ASK":    1.12345,
				"BID":    1.12340,
				"TIME":   time.Now().Format("2006.01.02 15:04:05.000"),
			}
			send(conn, resp)
		case "ORDER_SEND":
			resp := map[string]interface{}{
				"MSG":        "ORDER_SEND",
				"RETCODE":    10009,
				"DEAL":       2015119247,
				"ORDER":      2020570871,
				"VOLUME":     req["VOLUME"],
				"PRICE":      1.12345,
				"REQUEST_ID": 3136973155,
			}
			send(conn, resp)
		case "TRACK_PRICES":
			// ack
			resp := map[string]interface{}{"MSG": "TRACK_PRICES", "SUCCESS": []string{}}
			send(conn, resp)
			// send a few ticks periodically
			for i := 0; i < 10; i++ {
				tick := map[string]interface{}{
					"TIME":   time.Now().Format("2006.01.02 15:04:05.000"),
					"SYMBOL": req["SYMBOLS"],
					"ASK":    1.12345 + float64(i)*0.00001,
					"BID":    1.12340 + float64(i)*0.00001,
					"VOLUME": 100 + i,
				}
				send(conn, tick)
				time.Sleep(500 * time.Millisecond)
			}
		default:
			// echo back
			resp := map[string]interface{}{"MSG": "UNKNOWN", "ORIG": req}
			send(conn, resp)
		}
	}
}

func send(conn net.Conn, v interface{}) {
	b, _ := json.Marshal(v)
	conn.Write(append(b, '\r', '\n'))
}
