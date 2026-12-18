package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

type Seat struct {
	Name, Status string
	Chips        int
	Own          bool
}
type View struct {
	Seats                                  []Seat
	Round, Total, Stage, Pot, Target, Turn int
	Question                               string
	Hints                                  []string
	History, Result, Guess                 string
}

func countActive(ps []*Player) int {
	n := 0
	for _, p := range ps {
		if !p.fold {
			n++
		}
	}
	return n
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
func table(ps []*Player, q Question, round, total, stage, pot, target, turn int, history, result string) {
	for i, p := range ps {
		v := View{Round: round, Total: total, Stage: stage, Pot: pot, Target: target, Turn: turn, Question: q.Question, Hints: q.Hints[:stage], History: history, Result: result}
		if p.locked {
			v.Guess = fmt.Sprintf("%g [GESPERRT]", p.guess)
		}
		for j, a := range ps {
			v.Seats = append(v.Seats, Seat{clean(a.name), a.status, a.chips, i == j})
		}
		b, _ := json.Marshal(v)
		if p.c == nil {
			drawJSON(string(b))
		} else {
			fmt.Fprintln(p.c, "UI "+string(b))
		}
	}
}
func col(n int, s string) string { return fmt.Sprintf("\x1b[%dm%s\x1b[0m", n, s) }
func fit(s string, n int) string {
	r := []rune(clean(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r) + strings.Repeat(" ", n-len(r))
}
func drawJSON(s string) {
 var v View
 if json.Unmarshal([]byte(s), &v)!=nil {return}
 fmt.Print("\x1b[2J\x1b[H")
 fmt.Println(col(93,"╔══════════════════════════════════════════════════════════════════════╗"))
 fmt.Println(col(93,"║"+fit(fmt.Sprintf("  ♠ GUESS POKER · CASINO   |   RUNDE %02d/%02d",v.Round,v.Total),70)+"║"))
 fmt.Println(col(93,"╚══════════════════════════════════════════════════════════════════════╝"))
 own:=0
 for i,p:=range v.Seats {if p.Own {own=i}}
 order:=[]int{}
 for j:=1;j<len(v.Seats);j++ {order=append(order,(own+j)%len(v.Seats))}
 card:=func(i,line int) string {
 if i<0 || i>=len(v.Seats) {return strings.Repeat(" ",22)}
 p:=v.Seats[i]; c:=37
 if p.Own {c=96}
 if p.Status=="FOLD" || p.Status=="Ausgeschieden" {c=31}
 if p.Status=="CHECK" || p.Status=="CALL" {c=92}
 if strings.HasPrefix(p.Status,"RAISE") || p.Status=="GEWINNER" {c=93}
 name:=p.Name; if p.Own {name+=" · DU"}
 if i==v.Turn {c=95;name="▶ "+name}
 lines:=[]string{"╭────────────────────╮","│"+fit(name,20)+"│","│"+fit(fmt.Sprintf("◆ %d Chips",p.Chips),20)+"│","│"+fit(p.Status,20)+"│","╰────────────────────╯"}
 if i==v.Turn {lines[0]="┏━━━━━━━━━━━━━━━━━━━━┓";lines[4]="┗━━━━━━━━━━━━━━━━━━━━┛"}
 return col(c,lines[line])
 }
 row:=func(ids []int){for l:=0;l<5;l++ {fmt.Print("  ");for _,i:=range ids {fmt.Print(card(i,l),"  ")};fmt.Println()}}
 top:=[]int{-1,-1,-1}; bottom:=[]int{-1,own,-1}
 if len(order)>0 {top[1]=order[0]}
 if len(order)>1 {top[0]=order[0];top[1]=order[1]}
 if len(order)>2 {top[2]=order[2]}
 if len(order)>3 {bottom[0]=order[3]}
 if len(order)>4 {bottom[2]=order[4]}
 left,right:=-1,-1
 if len(order)>5 {left=order[5]}
 if len(order)>6 {right=order[6]}
 row(top)
 dots:=strings.Repeat("● ",v.Stage)+strings.Repeat("○ ",3-v.Stage)
 felt:=[]string{"╭────────────────────╮","│"+fit("      ♠ ♥ ♣ ♦",20)+"│","│"+fit(fmt.Sprintf(" POT: %d",v.Pot),20)+"│","│"+fit(fmt.Sprintf(" GEBOT: %d",v.Target),20)+"│","│"+fit(" HINTS: "+dots,20)+"│","╰────────────────────╯"}
 for l,t:=range felt {a,b:=strings.Repeat(" ",22),strings.Repeat(" ",22);if l<5 {a=card(left,l);b=card(right,l)};fmt.Println("  "+a+"  "+"\x1b[48;5;22;38;5;220m"+t+"\x1b[0m"+"  "+b)}
 row(bottom)
 fmt.Println(col(96,"── FRAGE ──────────────────────────────────────────────────────────────"))
 wrap:=func(prefix,body string,c int){words:=strings.Fields(clean(body));line:=prefix;for _,w:=range words {if len([]rune(line+" "+w))>70 {fmt.Println(col(c,line));line="    "+w}else{line+=" "+w}};fmt.Println(col(c,line))}
 wrap(" ",v.Question,97)
 for i:=0;i<3;i++ {if i<len(v.Hints){wrap(fmt.Sprintf(" %02d",i+1),v.Hints[i],93)}else{fmt.Println(col(90,fmt.Sprintf(" %02d  ░░░░░░░░░░░░░░  VERDECKT",i+1)))}}
 fmt.Println(col(96,"── DEINE HAND ─────────────────────────────────────────────────────────"))
 fmt.Println(col(96,"  Schätzung: "+clean(v.Guess)))
 wrap("  Letzte Aktion:",v.History,37)
 if v.Result!="" {wrap("  ★",v.Result,93)} else if v.Turn==own {fmt.Println(col(95,"  ▶ DU BIST DRAN"))} else if v.Turn>=0 {fmt.Println(col(90,"  Warte auf "+clean(v.Seats[v.Turn].Name)))}
}
