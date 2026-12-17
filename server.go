package main

import (
	"bytes"
	"errors"
	"log"
	"net"
	"os"
)

// StartUDPServer listens for UDP datagrams on udpAddr, starts the HTTP
// dashboard on httpAddr, and serves until the UDP socket fails.
func StartUDPServer(udpAddr, httpAddr string) error {
	logger := log.New(os.Stdout, "[SERVER]: ", log.Ldate|log.Ltime|log.Lshortfile)
	addr, err := net.ResolveUDPAddr("udp", udpAddr)
	if err != nil {
		return err
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	mm := NewMapManager(conn)

	// Start HTTP dashboard for monitoring rooms & connected clients
	go StartHTTPServer(httpAddr, mm)

	logger.Printf("UDP Server started on %s\n", conn.LocalAddr())
	serveUDP(conn, mm, logger)
	return nil
}

// serveUDP reads datagrams from conn and dispatches them by their first
// (opcode) byte. It returns when conn is closed.
func serveUDP(conn *net.UDPConn, mm MapManager, logger *log.Logger) {
	buffer := make([]byte, 1024)
	for {
		n, remoteAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			logger.Println("[WARN] Read error:", err)
			continue
		}

		if n < 1 {
			continue // Ignore empty datagrams to prevent panics
		}

		msg := buffer[:n]

		switch DetermineServiceType(msg[0]) {
		case Create:
			mm.CreateRoom(remoteAddr)
		case Join:
			mm.JoinRoom(remoteAddr, roomKey(msg[1:]))
		case Leave:
			mm.LeaveRoom(remoteAddr)
		case Broad:
			// The message is handed to the room worker goroutine, so it must
			// not alias buffer, which the next ReadFromUDP overwrites.
			mm.BroadCast(remoteAddr, bytes.Clone(msg[1:]))
		case Stun:
			mm.Stun(remoteAddr)
		case Discover:
			mm.Discover(remoteAddr)
		default:
			if _, err := conn.WriteToUDP([]byte("Unknown"), remoteAddr); err != nil {
				logger.Println("[WARN] Write error:", err)
			}
		}
	}
}
