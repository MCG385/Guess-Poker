package main

import (
 "fmt"
 "os"
 "strings"
 tea "github.com/charmbracelet/bubbletea"
 "github.com/charmbracelet/bubbles/textinput"
 "github.com/charmbracelet/lipgloss"
)

type promptModel struct {
 label string
 field textinput.Model
 choices []string
 values []string
 selected int
 result string
 cancelled bool
 width int
}
func (m promptModel) Init() tea.Cmd { return textinput.Blink }
func (m promptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 switch k:=msg.(type) {
 case tea.WindowSizeMsg: m.width=k.Width; m.field.Width=k.Width-8; if m.field.Width<8 {m.field.Width=8}; if m.field.Width>60 {m.field.Width=60}
 case tea.KeyMsg:
  switch k.String() {
  case "ctrl+c": m.cancelled=true; return m,tea.Quit
  case "esc": if strings.Contains(m.label,"Erhöhen um") {m.result="x";return m,tea.Quit}
  case "enter":
   if len(m.choices)>0 {m.result=m.values[m.selected]} else {m.result=m.field.Value()}
   return m,tea.Quit
  case "up","left": if len(m.choices)>0 {m.selected=(m.selected+len(m.choices)-1)%len(m.choices);return m,nil}
  case "down","right": if len(m.choices)>0 {m.selected=(m.selected+1)%len(m.choices);return m,nil}
  }
  if len(m.choices)>0 {for _,v:=range m.values {if strings.EqualFold(k.String(),v){m.result=v;return m,tea.Quit}};return m,nil}
 }
 var cmd tea.Cmd
 m.field,cmd=m.field.Update(msg)
 return m,cmd
}
func (m promptModel) View() string {
 gold:=lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true)
 active:=lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Background(lipgloss.Color("22")).Bold(true)
 var b strings.Builder
 if m.width>20 {b.WriteString(gold.Width(m.width-2).Render(strings.TrimSpace(m.label))+"\n")}else{b.WriteString(gold.Render(strings.TrimSpace(m.label))+"\n")}
 if len(m.choices)>0 {for i,c:=range m.choices {if i==m.selected {b.WriteString(active.Render(" ▶ "+c+" ")+"\n")}else{b.WriteString("   "+c+"\n")}};b.WriteString("↑ ↓  Auswählen · Enter bestätigen")}else{b.WriteString(m.field.View()+"\nEnter bestätigen")}
 return b.String()
}
func terminalAsk(label string) string {
 f:=textinput.New();f.Focus();f.CharLimit=120;f.Width=40
 if strings.Contains(label,"Lobby-Passwort"){f.EchoMode=textinput.EchoPassword}
 m:=promptModel{label:label,field:f}
 if strings.Contains(label,"Online-Lobby hosten") {m.label="♠ ♥ ♣ ♦  GUESS POKER v10.1\nULTIMATE EDITION · HAUPTMENÜ";m.choices=[]string{"Online hosten","Online beitreten","LAN hosten","LAN beitreten","Karriere","Beenden","Gegen Bots"};m.values=[]string{"1","2","3","4","5","6","7"}}
 if strings.Contains(label,"Check/Call") {m.choices=[]string{"Check / Call","Raise","Fold"};m.values=[]string{"c","r","f"}}
 result,err:=tea.NewProgram(m).Run()
 if err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 final:=result.(promptModel);if final.cancelled {os.Exit(0)}
 return strings.TrimSpace(final.result)
}
