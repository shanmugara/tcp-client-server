package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:9000", "TCP server address (e.g. localhost:9000)")
	interval := flag.Duration("interval", 2*time.Second, "interval between messages")
	flag.Parse()

	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to connect to %s: %v", *addr, err)
	}
	defer conn.Close()

	log.Printf("connected to %s", *addr)

	reader := bufio.NewReader(conn)

	for i := 1; ; i++ {
		msg := fmt.Sprintf("hello from client, message #%d\n", i)
		if _, err := fmt.Fprint(conn, msg); err != nil {
			log.Printf("write error: %v", err)
			os.Exit(1)
		}
		log.Printf("sent: %s", msg)

		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		response, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("read error: %v", err)
			os.Exit(1)
		}
		log.Printf("received: %s", response)

		time.Sleep(*interval)
	}
}
