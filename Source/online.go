package main

import (
	"bufio"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// MQTT 3.1.1 over TLS, public relay. No external dependencies.
type mqtt struct {
	c  net.Conn
	r  *bufio.Reader
	mu sync.Mutex
}

func token(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func field(s string) []byte { return append([]byte{byte(len(s) >> 8), byte(len(s))}, []byte(s)...) }
func (m *mqtt) packet(t byte, b []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := []byte{t}
	n := len(b)
	for {
		x := byte(n % 128)
		n /= 128
		if n > 0 {
			x |= 128
		}
		h = append(h, x)
		if n == 0 {
			break
		}
	}
	m.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, e := m.c.Write(append(h, b...))
	return e
}
func (m *mqtt) next() (byte, []byte, error) {
	t, e := m.r.ReadByte()
	if e != nil {
		return 0, nil, e
	}
	n, k := 0, 1
	for i := 0; i < 4; i++ {
		x, e := m.r.ReadByte()
		if e != nil {
			return 0, nil, e
		}
		n += int(x&127) * k
		if x&128 == 0 {
			if n > 1<<20 {
				return 0, nil, fmt.Errorf("packet too large")
			}
			b := make([]byte, n)
			_, e = io.ReadFull(m.r, b)
			return t, b, e
		}
		k *= 128
	}
	return 0, nil, fmt.Errorf("invalid packet")
}
func connectMQ(topic string) (*mqtt, error) {
	host := "broker.emqx.io"
	c, e := tls.DialWithDialer(&net.Dialer{Timeout: 12 * time.Second}, "tcp", host+":8883", &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if e != nil {
		return nil, e
	}
	m := &mqtt{c: c, r: bufio.NewReader(c)}
	fail := func(e error) (*mqtt, error) { c.Close(); return nil, e }
	c.SetReadDeadline(time.Now().Add(12 * time.Second))
	b := append(field("MQTT"), 4, 2, 0, 30)
	b = append(b, field("gp-"+token(8))...)
	if e = m.packet(16, b); e != nil {
		return fail(e)
	}
	t, b, e := m.next()
	if e != nil {
		return fail(e)
	}
	if t != 32 || len(b) != 2 || b[1] != 0 {
		return fail(fmt.Errorf("MQTT connect rejected"))
	}
	b = append([]byte{0, 1}, field(topic)...)
	b = append(b, 0)
	if e = m.packet(130, b); e != nil {
		return fail(e)
	}
	t, b, e = m.next()
	if e != nil {
		return fail(e)
	}
	if t != 144 || len(b) < 3 || b[2] != 0 {
		return fail(fmt.Errorf("MQTT subscribe rejected"))
	}
	c.SetReadDeadline(time.Time{})
	go func() {
		tick := time.NewTicker(10 * time.Second)
		defer tick.Stop()
		for range tick.C {
			if m.packet(192, nil) != nil {
				return
			}
		}
	}()
	return m, nil
}
func (m *mqtt) pub(topic string, b []byte) error { return m.packet(48, append(field(topic), b...)) }
func (m *mqtt) receive() (string, []byte, error) {
	for {
		t, b, e := m.next()
		if e != nil {
			return "", nil, e
		}
		if t>>4 != 3 {
			continue
		}
		if len(b) < 2 {
			continue
		}
		n := int(b[0])*256 + int(b[1])
		if n > len(b)-2 {
			continue
		}
		return string(b[2 : 2+n]), b[2+n:], nil
	}
}

type relayAddr string

func (a relayAddr) Network() string { return "mqtt" }
func (a relayAddr) String() string  { return string(a) }

type relayListener struct {
	m        *mqtt
	base     string
	incoming chan net.Conn
	done     chan struct{}
	once     sync.Once
}

func (l *relayListener) Addr() net.Addr { return relayAddr(l.base) }
func (l *relayListener) Close() error   { l.once.Do(func() { close(l.done); l.m.c.Close() }); return nil }
func (l *relayListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.incoming:
		return c, nil
	case <-l.done:
		return nil, io.EOF
	}
}

// Each peer uses its own pair of MQTT topics. A pipe adapts messages to the existing game protocol.
func bridge(m *mqtt, topic string, p net.Conn) {
	defer p.Close()
	b := make([]byte, 8192)
	for {
		n, e := p.Read(b)
		if n > 0 {
			if m.pub(topic, b[:n]) != nil {
				return
			}
		}
		if e != nil {
			m.pub(topic, nil)
			return
		}
	}
}
func onlineListen() (net.Listener, error) {
	code := strings.ToUpper(token(12))
	base := "guesspoker/v2/" + code
	m, e := connectMQ(base + "/up/+")
	if e != nil {
		return nil, e
	}
	l := &relayListener{m: m, base: base, incoming: make(chan net.Conn, 8), done: make(chan struct{})}
	fmt.Println("Online-Lobby-Code:", code)
	go func() {
		peers := map[string]net.Conn{}
		defer func() {
			for _, p := range peers {
				p.Close()
			}
			l.Close()
		}()
		for {
			t, b, e := m.receive()
			if e != nil {
				return
			}
			id := strings.TrimPrefix(t, base+"/up/")
			if len(id) != 16 {
				continue
			}
			p := peers[id]
			if p == nil {
				if string(b) != "JOIN" || len(peers) >= 7 {
					continue
				}
				a, z := net.Pipe()
				peers[id] = z
				go bridge(m, base+"/down/"+id, z)
				if m.pub(base+"/down/"+id, []byte("OK")) != nil {
					return
				}
				select {
				case l.incoming <- a:
				case <-l.done:
					a.Close()
					return
				}
				continue
			}
			if len(b) == 0 {
				p.Close()
				delete(peers, id)
				continue
			}
			p.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, e = p.Write(b); e != nil {
				p.Close()
				delete(peers, id)
			}
		}
	}()
	return l, nil
}
func onlineDial(code string) (net.Conn, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 24 {
		return nil, fmt.Errorf("Ungueltiger Lobby-Code")
	}
	if _, e := hex.DecodeString(code); e != nil {
		return nil, e
	}
	base := "guesspoker/v2/" + code
	id := token(8)
	m, e := connectMQ(base + "/down/" + id)
	if e != nil {
		return nil, e
	}
	if e = m.pub(base+"/up/"+id, []byte("JOIN")); e != nil {
		m.c.Close()
		return nil, e
	}
	m.c.SetReadDeadline(time.Now().Add(15 * time.Second))
	_, b, e := m.receive()
	if e != nil || string(b) != "OK" {
		m.c.Close()
		return nil, fmt.Errorf("Lobby nicht erreichbar")
	}
	m.c.SetReadDeadline(time.Time{})
	a, z := net.Pipe()
	go bridge(m, base+"/up/"+id, z)
	go func() {
		defer z.Close()
		defer m.c.Close()
		for {
			_, b, e := m.receive()
			if e != nil || len(b) == 0 {
				return
			}
			if _, e = z.Write(b); e != nil {
				return
			}
		}
	}()
	return a, nil
}
