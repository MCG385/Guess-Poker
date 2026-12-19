package main
import ("encoding/json";"fmt";"os";"path/filepath")
type Career struct {Rounds,Wins,Exact,XP,BiggestWin int; Theme string}
func careerPath() string {d,e:=os.UserConfigDir();if e!=nil{return ""};return filepath.Join(d,"GuessPoker","career.json")}
func loadCareer() Career {p:=Career{Theme:"Classic"};if b,e:=os.ReadFile(careerPath());e==nil{_ = json.Unmarshal(b,&p)};return p}
func saveCareer(p Career) error {path:=careerPath();if path=="" {return fmt.Errorf("Profilordner nicht verfügbar")};if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return e};b,e:=json.MarshalIndent(p,"","  ");if e!=nil{return e};return os.WriteFile(path,b,0600)}
func recordCareer(win,exact bool,award int) {p:=loadCareer();p.Rounds++;p.XP+=10;if win {p.Wins++;p.XP+=25};if exact {p.Exact++;p.XP+=50};if award>p.BiggestWin {p.BiggestWin=award};if e:=saveCareer(p);e!=nil {fmt.Println(e)}}
func careerMenu() {p:=loadCareer();fmt.Printf("\n♠ KARRIERE\nLevel %d · %d/100 XP\nRunden: %d | Siege: %d | Volltreffer: %d\nGrößter Gewinn: %d Chips\n",1+p.XP/100,p.XP%100,p.Rounds,p.Wins,p.Exact,p.BiggestWin);if p.Wins>0 {fmt.Println("★ Erster Sieg")};if p.Exact>0 {fmt.Println("★ Volltreffer")};if p.Wins>=10 {fmt.Println("★ Casino Veteran")};if p.BiggestWin>=1000 {fmt.Println("★ High Roller")};if p.Rounds>=50 {fmt.Println("★ Stammspieler")};fmt.Println("Theme: "+p.Theme);if p.XP>=100 {if ask("Theme: 1 Classic, 2 Midnight: ")=="2" {p.Theme="Midnight"}else{p.Theme="Classic"};if e:=saveCareer(p);e!=nil {fmt.Println(e)}}else{fmt.Println("Midnight ab Level 2")};ask("Enter zurück: ")}
