package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
 "os"
 "time"
 "golang.org/x/term"
 "github.com/charmbracelet/lipgloss"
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
 if p.bot || p.disconnected {continue}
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
			p.c.SetWriteDeadline(time.Now().Add(10*time.Second))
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
var lastView View
var hasView bool
func terminalWidth() int {
 w,_,err:=term.GetSize(int(os.Stdout.Fd()));if err!=nil || w<1{return 80};return w
}
func casinoFrame(v View, width int) string {
 if width>120 {width=120};if width<20 {width=20}
 gold:=lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true)
 muted:=lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
 green:=lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
 var b strings.Builder
 b.WriteString(gold.Render("♠  GUESS POKER  /  ULTIMATE EDITION v10.1")+"\n")
 b.WriteString(muted.Render(fmt.Sprintf("RUNDE %02d/%02d  ·  HINWEIS %d/3",v.Round,v.Total,v.Stage))+"\n")
 b.WriteString(strings.Repeat("─",width-1)+"\n")
 cols:=width/26;if cols<1 {cols=1};if cols>4 {cols=4}
 cw:=(width-cols)/cols
 cards:=[]string{}
 for i,p:=range v.Seats {
  color:="245";if p.Own {color="51"};if p.Status=="FOLD" || p.Status=="Ausgeschieden" {color="160"};if i==v.Turn || p.Status=="GEWINNER" {color="220"}
  name:=p.Name;if p.Own {name+=" · DU"};if i==v.Turn {name="▶ "+name}
  card:=lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(color)).Width(cw-2).Render(fit(name,cw-2)+"\n"+fit(fmt.Sprintf("◆ %d Chips",p.Chips),cw-2)+"\n"+fit(p.Status,cw-2))
  cards=append(cards,card)
  if len(cards)==cols || i==len(v.Seats)-1 {b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,cards...)+"\n");cards=nil}
 }
 felt:=lipgloss.NewStyle().Width(width-2).Align(lipgloss.Center).Border(lipgloss.DoubleBorder()).BorderForeground(lipgloss.Color("34")).Foreground(lipgloss.Color("220")).Background(lipgloss.Color(feltColor()))
 b.WriteString(felt.Render(fmt.Sprintf("♠  ♥  ♣  ♦\nPOT  ◆ %d   |   GEBOT %d",v.Pot,v.Target))+"\n")
 b.WriteString(gold.Render("FRAGE")+"\n"+lipgloss.NewStyle().Width(width-1).Render(clean(v.Question))+"\n")
 for i:=0;i<3;i++ {if i<len(v.Hints){b.WriteString(green.Render(lipgloss.NewStyle().Width(width-1).Render(fmt.Sprintf("▣ %d  %s",i+1,clean(v.Hints[i]))))+"\n")}else{b.WriteString(muted.Render(fmt.Sprintf("▧ %d  VERDECKT",i+1))+"\n")}}
 if v.Guess!="" {b.WriteString("Deine Schätzung: "+clean(v.Guess)+"\n")}
 if v.History!="" {b.WriteString(muted.Render(lipgloss.NewStyle().Width(width-1).Render(clean(v.History)))+"\n")}
 if v.Result!="" {b.WriteString(gold.Render(lipgloss.NewStyle().Width(width-1).Render("★ SHOWDOWN ★\n"+clean(v.Result)))+"\n")}else if v.Turn>=0 && v.Turn<len(v.Seats) {b.WriteString(gold.Render("▶ "+clean(v.Seats[v.Turn].Name)+" ist dran")+"\n")}
 return b.String()
}
func drawJSON(s string) {
 var v View
 if json.Unmarshal([]byte(s),&v)!=nil{return}
 previous:=lastView
 animate:=hasView && previous.Round==v.Round && v.Pot>previous.Pot && v.Result==""
 if animate && os.Getenv("GUESSPOKER_NO_ANIMATION")=="" {
  for i:=1;i<=4;i++ {frame:=v;frame.Pot=previous.Pot+(v.Pot-previous.Pot)*i/4;fmt.Print("\x1b[2J\x1b[H",casinoFrame(frame,terminalWidth()));time.Sleep(35*time.Millisecond)}
 }
 lastView=v;hasView=true
 fmt.Print("\x1b[2J\x1b[H",casinoFrame(v,terminalWidth()))
 if v.Result!="" && previous.Result!=v.Result && os.Getenv("GUESSPOKER_SOUND")=="1" {fmt.Print("\a")}
}

func feltColor() string {if loadCareer().Theme=="Midnight" {return "17"};return "22"}
