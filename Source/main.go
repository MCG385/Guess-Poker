package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"time"
)

//go:embed questions.json
var data []byte

type Question struct {
	Question string
	Answer   float64
	Hints    []string
}
type Player struct {
	name        string
	chips, paid int
	guess       float64
	fold        bool
	locked      bool
	status      string
	c           net.Conn
	r           *bufio.Scanner
}

var input = bufio.NewScanner(os.Stdin)

func ask(s string) string {
	fmt.Print(s)
	if !input.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(input.Text())
}
func send(p *Player, s string) {
	if p.c == nil {
		fmt.Println(s)
	} else {
		p.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
		fmt.Fprintln(p.c, "MSG "+s)
	}
}
func read(p *Player, s string) string {
	if p.c == nil {
		return ask(s + " ")
	}
	p.c.SetDeadline(time.Now().Add(5 * time.Minute))
	if _, e := fmt.Fprintln(p.c, "ASK "+s); e != nil {
		p.fold = true
		return "fold"
	}
	if !p.r.Scan() {
		p.fold = true
		return "fold"
	}
	return strings.TrimSpace(p.r.Text())
}
func broadcast(ps []*Player, s string) {
	for _, p := range ps {
		send(p, s)
	}
}
func client(addr string, online bool) {
	if !strings.Contains(addr, ":") {
		addr += ":7777"
	}
	var c net.Conn
	var e error
	if online {
		c, e = onlineDial(strings.TrimSuffix(addr, ":7777"))
	} else {
		c, e = net.DialTimeout("tcp", addr, 10*time.Second)
	}
	if e != nil {
		fmt.Println(e)
		return
	}
	defer c.Close()
	r := bufio.NewScanner(c)
	for r.Scan() {
		s := r.Text()
		if strings.HasPrefix(s, "ASK ") {
			fmt.Fprintln(c, ask(s[4:]+" "))
		} else {
			if strings.HasPrefix(s, "UI ") {
				drawJSON(s[3:])
			} else {
				fmt.Println(strings.TrimPrefix(s, "MSG "))
			}
		}
	}
	fmt.Println("Verbindung beendet.")
}
func host(online bool) {
	name := ask("Dein Name: ")
	n, e := strconv.Atoi(ask("Spielerzahl inklusive dir (2-8): "))
	if e != nil || n < 2 || n > 8 {
		return
	}
	var l net.Listener
	if online {
		l, e = onlineListen()
	} else {
		l, e = net.Listen("tcp", ":7777")
	}
	if e != nil {
		fmt.Println(e)
		return
	}
	defer l.Close()
	if !online {
		fmt.Println("Lobby offen auf Port 7777. Adressen:")
		as, _ := net.InterfaceAddrs()
		for _, a := range as {
			if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && !ip.IP.IsLoopback() {
				fmt.Println(ip.IP)
			}
		}
	}
	ps := []*Player{{name: name, chips: 1000}}
	for len(ps) < n {
		c, e := l.Accept()
		if e != nil {
			return
		}
		p := &Player{c: c, r: bufio.NewScanner(c), chips: 1000}
		p.name = read(p, "Dein Name:")
		if p.fold {
			c.Close()
			continue
		}
		ps = append(ps, p)
		broadcast(ps, fmt.Sprintf("%s beigetreten (%d/%d)", p.name, len(ps), n))
	}
	if !online {
		l.Close()
	}
	defer func() {
		for _, p := range ps {
			if p.c != nil {
				p.c.Close()
			}
		}
	}()
	var qs []Question
	raw := data
	if exe, err := os.Executable(); err == nil {
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "questions.json")); err == nil {
			raw = b
		}
	}
	if err := json.Unmarshal(raw, &qs); err != nil || len(qs) == 0 {
		broadcast(ps, "Ungueltiger Fragenpool.")
		return
	}
	for _, q := range qs {
		if len(q.Hints) != 3 || q.Question == "" {
			broadcast(ps, "Ungueltige Frage.")
			return
		}
	}
	rand.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
	if len(qs) > 10 {
		qs = qs[:10]
	}
	for round, q := range qs {
		pot := 0
		for _, p := range ps {
			p.fold = p.chips < 20
			p.locked = false
			p.status = "Wartet"
			p.paid = 0
			if p.fold {
				p.status = "Ausgeschieden"
			}
		}
		if countActive(ps) < 2 {
			break
		}
		for _, p := range ps {
			if !p.fold {
				p.chips -= 20
				pot += 20
			}
		}
		stage := 0
		target := 0
		history := "Grundeinsatz: 20 Chips"
		show := func(turn int, result string) {
			table(ps, q, round+1, len(qs), stage, pot, target, turn, history, result)
		}
		for i, p := range ps {
			if p.fold {
				continue
			}
			for {
				show(i, "")
				v := read(p, "Einmalige Schaetzung (oder fold):")
				if p.fold || strings.EqualFold(v, "fold") {
					p.fold = true
					p.status = "FOLD"
					break
				}
				x, e := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
				if e == nil && !math.IsNaN(x) && !math.IsInf(x, 0) {
					p.guess = x
					p.locked = true
					p.status = "Gesperrt"
					break
				}
			}
		}
		for stage = 0; stage <= 3 && countActive(ps) > 1; stage++ {
			target = 0
			raises := 0
			pending := map[int]bool{}
			for i, p := range ps {
				p.paid = 0
				if !p.fold {
					pending[i] = true
					p.status = "Wartet"
				}
			}
			for len(pending) > 0 && countActive(ps) > 1 {
				for i, p := range ps {
					if !pending[i] || p.fold || countActive(ps) <= 1 {
						continue
					}
					due := target - p.paid
					for {
						show(i, "")
						v := strings.ToLower(read(p, fmt.Sprintf("[F] Fold | [C] Check/Call %d | [R] Raise +20 (Enter):", due)))
						if p.fold || v == "f" || v == "fold" {
							p.fold = true
							p.status = "FOLD"
							break
						}
						if v == "c" {
							if due == 0 {
								v = "check"
							} else {
								v = "call"
							}
						}
						if v == "r" {
							v = "raise"
						}
						cost := due
						if v == "raise" {
							ok := raises < 3 && p.chips >= due+20
							for _, a := range ps {
								if a != p && !a.fold && a.chips < target+20-a.paid {
									ok = false
								}
							}
							if !ok {
								history = "Raise nicht moeglich"
								continue
							}
							target += 20
							raises++
							cost += 20
							for j, a := range ps {
								if j != i && !a.fold {
									pending[j] = true
								}
							}
						} else if v != "call" && (v != "check" || due != 0) {
							history = "Ungueltige Aktion"
							continue
						}
						if cost > p.chips {
							history = "Nicht genug Chips"
							continue
						}
						p.chips -= cost
						p.paid += cost
						pot += cost
						p.status = strings.ToUpper(v)
						break
					}
					delete(pending, i)
					history = p.name + ": " + p.status
					show(-1, "")
				}
			}
		}
		if stage > 3 {
			stage = 3
		}
		best := math.Inf(1)
		var winners []*Player
		for _, p := range ps {
			if p.fold {
				continue
			}
			d := math.Abs(p.guess - q.Answer)
			if d < best {
				best = d
				winners = nil
			}
			if d == best {
				winners = append(winners, p)
			}
		}
		if len(winners) == 0 {
			winners = ps
		}
		names := []string{}
		for i, p := range winners {
			p.chips += pot / len(winners)
			if i < pot%len(winners) {
				p.chips++
			}
			p.status = "GEWINNER"
			names = append(names, p.name)
		}
		show(-1, fmt.Sprintf("Loesung: %g | %s gewinnt %d Chips", q.Answer, strings.Join(names, ", "), pot))
		for _, p := range ps {
			if p.locked && !p.fold {
				broadcast(ps, fmt.Sprintf("%s: %g (Abweichung %g)", p.name, p.guess, math.Abs(p.guess-q.Answer)))
			}
		}
		if round+1 < len(qs) {
			ask("Enter fuer naechste Frage: ")
		}
	}

	broadcast(ps, "Spiel beendet!")
}
func main() {
	enableANSI()
	fmt.Println("\x1b[1;33m=== GUESS POKER v4 ===\x1b[0m")
	switch ask("1) Online-Lobby hosten\n2) Online-Lobby beitreten\n3) LAN hosten\n4) LAN beitreten\nAuswahl: ") {
	case "1":
		host(true)
	case "2":
		client(ask("Lobby-Code: "), true)
	case "3":
		host(false)
	case "4":
		client(ask("IP oder Hostname (optional :Port): "), false)
	}
	ask("Enter zum Beenden.")
}
