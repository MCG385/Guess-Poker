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
	if json.Unmarshal([]byte(s), &v) != nil {
		return
	}
	fmt.Print("\x1b[2J\x1b[H")
	fmt.Println(col(33, fmt.Sprintf("=== GUESS POKER | RUNDE %d/%d ===", v.Round, v.Total)))
	card := func(i int, line int) string {
		if i < 0 || i >= len(v.Seats) {
			return strings.Repeat(" ", 22)
		}
		p := v.Seats[i]
		c := 37
		if p.Own {
			c = 36
		}
		switch p.Status {
		case "FOLD":
			c = 31
		case "CHECK", "CALL":
			c = 32
		case "RAISE", "GEWINNER":
			c = 33
		}
		if i == v.Turn {
			c = 95
		}
		name := p.Name
		if p.Own {
			name += " (DU)"
		}
		if i == v.Turn {
			name = "> " + name
		}
		t := []string{"+--------------------+", "|" + fit(name, 20) + "|", "|" + fit(fmt.Sprintf("%d Chips", p.Chips), 20) + "|", "|" + fit(p.Status, 20) + "|", "+--------------------+"}
		return col(c, t[line])
	}
	rows := [][]int{{-1, 0, -1}, {1, -1, 2}, {3, -1, 4}, {5, 6, 7}}
	if len(v.Seats) == 2 {
		rows = [][]int{{-1, 0, -1}, {-1, -1, -1}, {-1, 1, -1}}
	}
	for ri, row := range rows {
		if ri > 1 && len(v.Seats) < 4 && len(v.Seats) != 2 {
			break
		}
		if ri == 3 && len(v.Seats) < 6 {
			break
		}
		for l := 0; l < 5; l++ {
			mid := card(row[1], l)
			if row[1] < 0 && ri == 1 {
				t := []string{"                      ", "      POKER TISCH     ", fmt.Sprintf("      POT: %d", v.Pot), fmt.Sprintf("      GEBOT: %d", v.Target), "                      "}
				mid = col(42, fit(t[l], 22))
			}
			fmt.Println(card(row[0], l), mid, card(row[2], l))
		}
	}
	fmt.Println(col(96, clean(v.Question)))
	for i := 0; i < 3; i++ {
		if i < len(v.Hints) {
			fmt.Println(col(33, fmt.Sprintf("TIPP %d: %s", i+1, clean(v.Hints[i]))))
		} else {
			fmt.Printf("TIPP %d: [verdeckt]\n", i+1)
		}
	}
	fmt.Println(col(36, "Deine Schaetzung: "+v.Guess))
	fmt.Println(clean(v.History))
	if v.Result != "" {
		fmt.Println(col(93, v.Result))
	}
}
