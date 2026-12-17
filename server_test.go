package main

import (
	"errors"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	replyTimeout   = 2 * time.Second
	silenceTimeout = 200 * time.Millisecond
)

// startTestServer runs the UDP server on a random loopback port and returns
// its address. The HTTP dashboard is not started.
func startTestServer(t *testing.T) *net.UDPAddr {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	mm := NewMapManager(conn)
	go serveUDP(conn, mm, log.New(io.Discard, "", 0))
	return conn.LocalAddr().(*net.UDPAddr)
}

type testClient struct {
	t    *testing.T
	conn *net.UDPConn
}

func newTestClient(t *testing.T, server *net.UDPAddr) *testClient {
	t.Helper()
	conn, err := net.DialUDP("udp", nil, server)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return &testClient{t: t, conn: conn}
}

func (c *testClient) send(op ServiceType, payload string) {
	c.t.Helper()
	if _, err := c.conn.Write(append([]byte{byte(op)}, payload...)); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

// recv returns the next datagram, failing the test if none arrives in time.
func (c *testClient) recv() string {
	c.t.Helper()
	buf := make([]byte, 1024)
	c.conn.SetReadDeadline(time.Now().Add(replyTimeout))
	n, err := c.conn.Read(buf)
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	return string(buf[:n])
}

func (c *testClient) expect(want string) {
	c.t.Helper()
	if got := c.recv(); got != want {
		c.t.Fatalf("got %q, want %q", got, want)
	}
}

func (c *testClient) expectPrefix(prefix string) string {
	c.t.Helper()
	got := c.recv()
	if !strings.HasPrefix(got, prefix) {
		c.t.Fatalf("got %q, want prefix %q", got, prefix)
	}
	return got
}

// expectSilence fails the test if any datagram arrives within silenceTimeout.
func (c *testClient) expectSilence() {
	c.t.Helper()
	buf := make([]byte, 1024)
	c.conn.SetReadDeadline(time.Now().Add(silenceTimeout))
	n, err := c.conn.Read(buf)
	if err == nil {
		c.t.Fatalf("expected no datagram, got %q", buf[:n])
	}
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		c.t.Fatalf("read: %v", err)
	}
}

func (c *testClient) createRoom() string {
	c.t.Helper()
	c.send(Create, "")
	key := strings.TrimPrefix(c.expectPrefix("room created "), "room created ")
	if len(key) != 6 {
		c.t.Fatalf("room key %q is not 6 characters", key)
	}
	return key
}

func (c *testClient) joinRoom(key string) {
	c.t.Helper()
	c.send(Join, key)
	c.expectPrefix("client " + c.conn.LocalAddr().String() + " joined room " + key)
}

func TestCreateJoinBroadcast(t *testing.T) {
	srv := startTestServer(t)
	host := newTestClient(t, srv)
	guest := newTestClient(t, srv)

	key := host.createRoom()
	guest.send(Join, key)
	guest.expect("client " + guest.conn.LocalAddr().String() + " joined room " + key + ", room cap 2/4")

	host.send(Broad, "hello")
	host.expect("ok")
	guest.expect("hello")

	guest.send(Broad, "hi back")
	guest.expect("ok")
	host.expect("hi back")
}

func TestBroadcastStaysInRoom(t *testing.T) {
	srv := startTestServer(t)
	a1 := newTestClient(t, srv)
	a2 := newTestClient(t, srv)
	b1 := newTestClient(t, srv)
	b2 := newTestClient(t, srv)

	roomA := a1.createRoom()
	roomB := b1.createRoom()
	if roomA == roomB {
		t.Fatalf("two rooms share key %q", roomA)
	}
	a2.joinRoom(roomA)
	b2.joinRoom(roomB)

	a1.send(Broad, "only for room A")
	a1.expect("ok")
	a2.expect("only for room A")
	b1.expectSilence()
	b2.expectSilence()
}

func TestLeaveStopsDelivery(t *testing.T) {
	srv := startTestServer(t)
	host := newTestClient(t, srv)
	guest := newTestClient(t, srv)

	key := host.createRoom()
	guest.joinRoom(key)

	guest.send(Leave, "")
	guest.expect("client " + guest.conn.LocalAddr().String() + " left room " + key)

	host.send(Broad, "anyone?")
	host.expect("ok")
	guest.expectSilence()

	host.send(Leave, "")
	host.expectPrefix("client ")
	host.expect("room " + key + " close with no more client")

	guest.send(Join, key)
	guest.expect("room not exist: " + key)
}

func TestRoomCapacity(t *testing.T) {
	srv := startTestServer(t)
	host := newTestClient(t, srv)
	key := host.createRoom()
	for i := 0; i < 3; i++ {
		newTestClient(t, srv).joinRoom(key)
	}

	late := newTestClient(t, srv)
	late.send(Join, key)
	late.expect("room already full: " + key)
}

func TestAddressEchoAndDiscover(t *testing.T) {
	srv := startTestServer(t)
	host := newTestClient(t, srv)
	guest := newTestClient(t, srv)

	host.send(Stun, "")
	host.expect(host.conn.LocalAddr().String())

	key := host.createRoom()
	host.send(Discover, "")
	host.expect("no other peers in room")

	guest.joinRoom(key)
	host.send(Discover, "")
	host.expect(guest.conn.LocalAddr().String())
}

func TestInvalidInput(t *testing.T) {
	srv := startTestServer(t)
	c := newTestClient(t, srv)

	c.send(ServiceType(42), "garbage")
	c.expect("Unknown")

	c.send(Join, "nope00")
	c.expect("room not exist: nope00")

	c.send(Join, "")
	c.expect("room not exist: ")

	notInRoom := "client " + c.conn.LocalAddr().String() + " is not in any room"
	c.send(Broad, "hello?")
	c.expect(notInRoom)
	c.send(Discover, "")
	c.expect(notInRoom)

	c.send(Leave, "")
	c.expect("client not in any room " + c.conn.LocalAddr().String())

	// An empty datagram gets no reply and does not stop the server.
	if _, err := c.conn.Write(nil); err != nil {
		t.Fatalf("write empty datagram: %v", err)
	}
	c.expectSilence()
	c.createRoom()
}
