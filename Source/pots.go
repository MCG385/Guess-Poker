package main
import ("math";"sort")
func settlePots(ps []*Player, answer float64) []int {
 awards:=make([]int,len(ps))
 levels:=[]int{}
 for _,p:=range ps {if p.committed>0 {levels=append(levels,p.committed)}}
 sort.Ints(levels)
 prev:=0
 for _,level:=range levels {
  if level==prev {continue}
  contributors:=[]int{};eligible:=[]int{}
  for i,p:=range ps {if p.committed>=level {contributors=append(contributors,i);if !p.fold {eligible=append(eligible,i)}}}
  amount:=(level-prev)*len(contributors)
  if len(eligible)==0 {for _,i:=range contributors {awards[i]+=level-prev};prev=level;continue}
  best:=math.Inf(1); winners:=[]int{}
  for _,i:=range eligible {d:=math.Abs(ps[i].guess-answer);if d<best {best=d;winners=nil};if d==best {winners=append(winners,i)}}
  for j,i:=range winners {awards[i]+=amount/len(winners);if j<amount%len(winners){awards[i]++}}
  prev=level
 }
 return awards
}
