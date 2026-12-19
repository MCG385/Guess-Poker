package main
import ("fmt";"math";"math/rand";"strings")
func estimateQuestion(question string) float64 {
 q:=strings.ToLower(question);base:=100.0
 switch {case strings.Contains(q,"einwohner"):base=1000000;case strings.Contains(q,"jahr") && strings.Contains(q,"geboren"):base=1950;case strings.Contains(q,"jahr") && strings.Contains(q,"welchem"):base=1900;case strings.Contains(q,"kilometer"):base=1000;case strings.Contains(q,"meter"):base=150;case strings.Contains(q,"alter"):base=65}
 return math.Round(base*math.Exp(rand.NormFloat64()*0.6))
}
func botAction(p *Player,prompt string) string {
 if strings.Contains(prompt,"Schaetzung"){return fmt.Sprintf("%g",p.botEstimate)}
 if strings.Contains(prompt,"Check/Call"){var due,minimum,maximum int;fmt.Sscanf(prompt,"[F] Fold | [C] Check/Call %d | [R] Raise (%d–%d):",&due,&minimum,&maximum);if due>p.chips/3 && rand.Intn(3)==0{return "f"};if maximum>=minimum && minimum>0 && rand.Intn(5)==0{return "r"};return "c"}
 if strings.Contains(prompt,"Erhöhen um"){var minimum,maximum int;fmt.Sscanf(prompt,"Erhöhen um (%d–%d), X = zurück:",&minimum,&maximum);if minimum>0 && maximum>=minimum{return fmt.Sprint(minimum)};return "x"}
 return ""
}
