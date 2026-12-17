package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	clientMode := flag.Bool("client", false, "run the interactive Go test client instead of the server")
	udpAddr := flag.String("udp", ":8080", "UDP address the server listens on (or the client sends to with -client)")
	httpAddr := flag.String("http", ":8081", "HTTP address for the dashboard (server mode only)")
	flag.Parse()

	if *clientMode {
		if err := runClient(*udpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}

	if err := StartUDPServer(*udpAddr, *httpAddr); err != nil {
		log.Fatal(err)
	}
}

// runClient reads commands from stdin and sends them to the server until
// stdin is closed.
func runClient(serverAddr string) error {
	conn, err := ConnectUDP(serverAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	StartClientListener(conn)
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Message to send: ")
		if !scanner.Scan() {
			return scanner.Err() // nil on EOF
		}
		SendUDP(scanner.Text(), conn)
	}
}
