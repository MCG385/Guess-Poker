package main
import ("testing";"reflect")
func TestSidePots(t *testing.T){ps:=[]*Player{{committed:100,guess:10},{committed:500,guess:12},{committed:500,guess:20}};if got:=settlePots(ps,10);!reflect.DeepEqual(got,[]int{300,800,0}){t.Fatal(got)}}
func TestTie(t *testing.T){ps:=[]*Player{{committed:101,guess:9},{committed:101,guess:11},{committed:101,fold:true}};if got:=settlePots(ps,10);!reflect.DeepEqual(got,[]int{152,151,0}){t.Fatal(got)}}
func TestUncalled(t *testing.T){ps:=[]*Player{{committed:100,guess:10},{committed:500,guess:20}};if got:=settlePots(ps,10);!reflect.DeepEqual(got,[]int{200,400}){t.Fatal(got)}}
