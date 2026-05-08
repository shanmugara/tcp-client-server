package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", ":9000", "TCP address to listen on (e.g. :9000)")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *addr, err)
	}
	defer ln.Close()

	log.Printf("TCP server listening on %s", *addr)

	hostname := os.Getenv("POD_NAME")
	if hostname == "" {
		var err error
		hostname, err = os.Hostname()
		if err != nil {
			hostname = "unknown"
		}
	}
	log.Printf("hostname: %s", hostname)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleConn(conn, hostname)
	}
}

func handleConn(conn net.Conn, hostname string) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	log.Printf("new connection from %s", remote)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		log.Printf("[%s] received: %s", remote, line)

		response := fmt.Sprintf("[server] %s | host: %s | echo: %s\n",
			time.Now().UTC().Format(time.RFC3339), hostname, strings.TrimSpace(line))

		if _, err := fmt.Fprint(conn, response); err != nil {
			log.Printf("write error to %s: %v", remote, err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("read error from %s: %v", remote, err)
	}
	log.Printf("connection closed: %s", remote)
}
