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
 committed int
 bot bool
 disconnected bool
 botEstimate float64
	guess       float64
	fold        bool
	locked      bool
	status      string
	c           net.Conn
	r           *bufio.Scanner
}



func ask(s string) string { return terminalAsk(s) }
func send(p *Player, s string) {
	if p.bot {return}
 if p.c == nil {
		fmt.Println(s)
	} else {
		p.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
		fmt.Fprintln(p.c, "MSG "+s)
	}
}
func read(p *Player, s string) string {
 if p.bot {return botAction(p,s)}
	if p.c == nil {
		return ask(s + " ")
	}
	p.c.SetDeadline(time.Now().Add(5 * time.Minute))
	if _, e := fmt.Fprintln(p.c, "ASK "+s); e != nil {
		p.fold = true
        p.disconnected=true
		return "fold"
	}
	if !p.r.Scan() {
		p.fold = true
        p.disconnected=true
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
func host(online bool) { play(online,false) }
func play(online, solo bool) {
	name := ask("Dein Name: ")
	n, e := strconv.Atoi(ask("Spielerzahl inklusive dir (2-8): "))
	if e != nil || n < 2 || n > 8 {
		return
	}
	start := setting("Startchips", 1000, 20, 1000000)
	ante := setting("Grundeinsatz", 20, 1, start)
	minimum := setting("Mindest-Raise", 20, 1, start)
	limit := setting("Fragen pro Partie", 10, 1, 87)
 tournament := setting("Turnier: 0=Aus, 1=An",0,0,1)
 baseAnte := ante
	password := ""
 if !solo {password=ask("Lobby-Passwort (leer = keines): ")}
 ps := []*Player{{name:name,chips:start}}
 if solo {for i:=1;i<n;i++ {ps=append(ps,&Player{name:fmt.Sprintf("Bot %d",i),chips:start,bot:true})}} else {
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
	
	for len(ps) < n {
		c, e := l.Accept()
		if e != nil {
			return
		}
		p := &Player{c: c, r: bufio.NewScanner(c), chips: start}
		if password!="" {if read(p,"Lobby-Passwort:")!=password || p.fold {send(p,"Falsches Passwort.");c.Close();continue}}
		p.name = clean(read(p, "Dein Name:"))
		if p.fold {
			c.Close()
			continue
		}
		if strings.TrimSpace(p.name)=="" {c.Close();continue}
		if !strings.EqualFold(read(p,"Bereit? J = Ja, N = Nein:"),"j") || p.fold {c.Close();continue}
		ps = append(ps, p)
		broadcast(ps, fmt.Sprintf("✓ %s bereit (%d/%d)", p.name, len(ps), n))
	}
	if !online {
		l.Close()
	}
	}
 ask("Alle Spieler bereit. Enter zum Starten: ")
	broadcast(ps,"Die Partie beginnt!")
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
	if len(qs) > limit {
		qs = qs[:limit]
	}
	for round, q := range qs {
		pot := 0
        if tournament==1 {ante=baseAnte*(1+round/3)}
		for _, p := range ps {
			p.fold = p.chips <= 0 || p.disconnected
			p.locked = false
 if p.bot {p.botEstimate=estimateQuestion(q.Question)}
			p.status = "Wartet"
			p.paid = 0
            p.committed=0
			if p.fold {
				p.status = "Ausgeschieden"
			}
		}
		if countActive(ps) < 2 {
			break
		}
		for _, p := range ps {
			if !p.fold {
				cost:=ante;if cost>p.chips {cost=p.chips};p.chips-=cost;p.committed+=cost;pot+=cost
			}
		}
		stage := 0
		target := 0
		history := fmt.Sprintf("Grundeinsatz: %d Chips", ante)
		show := func(turn int, result string) {
			table(ps, q, round+1, len(qs), stage, pot, target, turn, history, result)
		}
		for i, p := range ps {
			if p.fold || countActive(ps) <= 1 {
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
				if !p.fold && p.chips>0 {
					pending[i] = true
					p.status = "Wartet"
				}
			}
			for len(pending) > 0 && countActive(ps) > 1 {
				for i, p := range ps {
					if p.fold || p.chips==0 {delete(pending,i);continue}
 if !pending[i] || countActive(ps) <= 1 {
						continue
					}
					due := target - p.paid
					for {
						show(i, "")
						maxRaise := p.chips-due
 if raises>=3 {maxRaise=0}
 canRespond:=false;for _,a:=range ps {if a!=p && !a.fold && a.chips>0 {canRespond=true}};if !canRespond {maxRaise=0}
						
						v := strings.ToLower(read(p, fmt.Sprintf("[F] Fold | [C] Check/Call %d | [R] Raise (%d–%d):", due, minimum, maxRaise)))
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
                        if cost>p.chips {cost=p.chips}
						if v == "raise" {
							if raises >= 3 || maxRaise < minimum { history = "Raise nicht möglich"; continue }
							amountText := read(p, fmt.Sprintf("Erhöhen um (%d–%d), X = zurück:", minimum,maxRaise))
							if p.fold { p.status = "FOLD"; break }
							if strings.EqualFold(amountText,"x") { continue }
							amount, err := strconv.Atoi(amountText)
							if err != nil || amount < minimum || amount > maxRaise { history = "Ungültiger Raise-Betrag"; continue }
							ok := p.chips >= due+amount
                            if !ok {
								history = "Raise nicht moeglich"
								continue
							}
							target += amount
							raises++
							cost += amount
							for j, a := range ps {
								if j != i && !a.fold && a.chips>0 {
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
                        p.committed+=cost
						pot += cost
						p.status = strings.ToUpper(v)
						if v == "raise" { p.status = fmt.Sprintf("RAISE +%d",cost-due) };if p.chips==0 {p.status="ALL-IN"}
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
        awards:=settlePots(ps,q.Answer)
        names:=[]string{}
        for i,p:=range ps {if awards[i]>0 {p.chips+=awards[i];p.status="GEWINNER";names=append(names,fmt.Sprintf("%s +%d",p.name,awards[i]))}}
        if ps[0].locked {recordCareer(awards[0]>0 && !ps[0].fold,ps[0].guess==q.Answer,awards[0])}
        show(-1,fmt.Sprintf("Loesung: %g | %s",q.Answer,strings.Join(names,", ")))
		for _, p := range ps {
			if p.locked && !p.fold {
				broadcast(ps, fmt.Sprintf("%s: %g (Abweichung %g)", p.name, p.guess, math.Abs(p.guess-q.Answer)))
			}
		}
		if round+1 < len(qs) {
			ask("Enter fuer naechste Frage: ")
		}
	}

	broadcast(ps, "Spiel beendet! Endstand:")
 for _,p:=range ps {broadcast(ps,fmt.Sprintf("%s: %d Chips",p.name,p.chips))}
 ask("Enter zurück zum Hauptmenü: ")
}
func main() {
	enableANSI()
	fmt.Print("\x1b[2J\x1b[H\x1b[1;33m╔══════════════════════════════════════╗\n║  ♠  GUESS POKER v10.1 · ULTIMATE EDITION  ║\n╚══════════════════════════════════════╝\x1b[0m\n")
	for { switch ask("1) Online-Lobby hosten\n2) Online-Lobby beitreten\n3) LAN hosten\n4) LAN beitreten\n5) Karriere\n6) Beenden\n7) Gegen Bots\nAuswahl: ") {
	case "1":
		host(true)
	case "2":
		client(ask("Lobby-Code: "), true)
	case "3":
		host(false)
	case "4":
		client(ask("IP oder Hostname (optional :Port): "), false)
 case "5": careerMenu()
 case "6": return
 case "7": play(false,true)
 default: return
 }
 }
}

func setting(label string, def, min, max int) int {
 for { s:=ask(fmt.Sprintf("%s [%d] (%d–%d): ",label,def,min,max)); if s=="" {return def}; n,e:=strconv.Atoi(s); if e==nil && n>=min && n<=max {return n}; fmt.Println("Ungültige Eingabe.") }
}
