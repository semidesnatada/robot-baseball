package main

import (
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/shubhang93/tablewr"
)

const MaxStrikes = 3
const StrikesVal = 0
const MaxBalls = 4
const BallsVal = 1
const HomeRunVal = 4

type PQPair struct {
	P float64
	Q float64
}

type GameId int

type GameState struct {
	Balls int
	Strikes int
	Value float64
	Transitions map[int]map[int]float64
	ReachProb float64
}

type GameStates map[int]map[int]GameState

func main() {

	t_0 := time.Now()

	// q and p as used in the function have the same meaning as in the problem definition

	// q_max = 0.2959679933742
	// for p_max = 0.2269732

	// This verifies the solution for p_max

	p_max := 0.2269732
	q := CheckQ32ForP(p_max)
	fmt.Println(q)

	// This checks values of q for many different p

	qs := []PQPair{}
	for p:= 0.22; p < 0.23; p += 0.0000001 {
		qs = append(qs, PQPair{
			P:p,
			Q:CheckQ32ForP(p),
		})
	}

	sort.SliceStable(qs, func(i, j int) bool {return qs[i].Q > qs[j].Q})

	// Prints all pairs, ranked by q. Not useful when checking many values of p
	// for rank, pair := range qs {
	// 	fmt.Println(rank, pair.P, pair.Q)
	// }

	// Print maximum q and value of p
	fmt.Printf("Q is maximised at p = %.10f, q = %.10f\n", qs[0].P, qs[0].Q)

	// example below - prints out table of state values and transition probabilities
	// note that this does not take into account probability of achieving a 
	// home run to arrive at a given state (so sum of probability of reaching
	// sink / end states does not equal 1).

	p := 0.5
	states := CreateInitialStates()
	for i := MaxBalls - 1; i >= 0; i-- {
		for j := MaxStrikes -1; j >= 0; j-- {
			stateVal := CalculateStateValue(p, i, j, states)
			states[i][j] = stateVal
		}
	}
	states.GetAllTransitionProbs()
	fmt.Printf("\nThis is a test set of states for p = %f\n", p)
	states.PrintStates()

	fmt.Printf("Solution reached in %v\n", time.Since(t_0))

}

func (states GameStates) PrintStates() {

	data := [][]string{
		{"balls", "strikes", "value", "transition Q"},
	}

	for balls, val := range states {
		for strikes, state := range val {
			data = append(data,
				[]string{fmt.Sprintf("%d", balls),
							fmt.Sprintf("%d", strikes),
							fmt.Sprintf("%f", state.Value),
							fmt.Sprintf("%f", state.ReachProb)})
		}
	}

		// fmt.Println(balls, strikes, state.Value)
		// if state.Transitions != nil {
		// 	fmt.Println("transitions to other states")
		// 	for ball, tr := range state.Transitions {
		// 		for strike, v := range tr {
		// 			fmt.Println(ball, strike, v)
		// 		}
		// 	}
		// } else {
		// 	fmt.Println("no transitions - final state")
		// }

	wr := tablewr.New(os.Stderr, 0, tablewr.WithSep())
	if err := wr.Write(data); err != nil {
		panic("write err:" + err.Error())
	}
}

func CreateInitialStates() GameStates {

	// generates all of the states which are sinks / game over states.
	
	states := make(GameStates)

	for i := 0; i<=MaxBalls; i++ {
		states[i] = make(map[int]GameState)
	}

	for i := 0 ; i < MaxStrikes; i++ {
		states[4][i] = GameState{
			Balls: 4,
			Strikes: i,
			Value: 1,
			Transitions: nil,
		}
	}
	for i := 0 ; i < MaxBalls; i++ {
		states[i][3] = GameState{
			Balls: i,
			Strikes: 3,
			Value: 0,
			Transitions: nil,
		}
	}

	return states
}

func CalculateStateValue(p float64, balls, strikes int, gs GameStates) GameState {

	// calculate the state value and 
	// probability of transition to each subsequent state
	// using the general formula for a 2x2 zero sum game.

	var a, b, c, d float64

	if balls + 1 == MaxBalls {
		a = 1
	} else {
		a = gs[balls + 1][strikes].Value
	}

	if strikes + 1 == MaxStrikes {
		b = 0
	} else {
		b = gs[balls][strikes + 1].Value
	}

	c = b

	d = HomeRunVal * p + (1 - p) * b

	// (ad - bc) / del
	// del = a + d - b - c
	
	del := a + d - b - c
	val := (a * d - b * c)/del

	tran_p := (d - c) / del
	b_plus_tran := tran_p * tran_p
	s_plus_tran := 2 * tran_p * (1 - tran_p) + (1 - p) * (1 - tran_p) * (1 - tran_p)

	// we do not need to worry about transitions to home run states, as these are completely
	// removed from the game, and no state depends on a home run state.
	// (so, we do no record them in the state map, nor record probability of getting a home run)
	// hr_tran := 2 * tran_p * (1 - tran_p) +  p * (1 - tran_p) * (1 - tran_p)

	ts := make(map[int]map[int]float64)
	ts[balls] = make(map[int]float64)
	ts[balls][strikes + 1] = s_plus_tran

	ts[balls + 1] = make(map[int]float64)
	ts[balls + 1][strikes] = b_plus_tran

	g := GameState{
		Balls: balls,
		Strikes: strikes,
		Value: val,
		Transitions: ts,
	}

	return g
}

func (gs GameStates) ConstructAtBatTranProb(balls, strikes int) float64 {
	// this function is probably not named very accurately - it is actually a recursive
	// function which doesn't necessarily calculate AtBat Transition Probabilities.

	// Rather, it will recursively calculate the probability of reaching of reaching 
	// a given state from the starting state

	if balls == 0 && strikes == 0 {
		return 1.0
	}

	var part_1, part_2 float64

	// the total probability of reaching this state depends on the probability of moving to
	// this state from the state with one fewer strike, plus the probability of 
	// moving to this state from the state with one fewer ball

	if strikes == 0 {
		part_1 = 0
	} else {
		part_1 = gs[balls][strikes - 1].Transitions[balls][strikes] * gs.ConstructAtBatTranProb(balls, strikes - 1)
	}

	if balls == 0 {
		part_2 = 0
	} else {
		part_2 = gs[balls - 1][strikes].Transitions[balls][strikes] * gs.ConstructAtBatTranProb(balls - 1, strikes)
	}

	return part_1 + part_2

}

func (gs GameStates) GetAllTransitionProbs() {
	// This function is inefficient for this particular puzzles.
	// it calculates the probability of reaching every state from the initial
	// state, whereas we only care about reaching state 3,2 from the initial state.

	// I have not altered the logic, however, as it enables verification by inspection
	
	for balls, state := range gs {
		for strikes := range state {
			entry, ok := gs[balls][strikes]
			if ok {
				entry.ReachProb = gs.ConstructAtBatTranProb(balls, strikes)
				gs[balls][strikes] = entry
			}
			
		}
	}
}

func CheckQ32ForP(p float64) float64 {

	// this function first calculates the value
	// of each possible state iteratively, starting from the 
	// states closest to the end of the game (as states earlier
	// in the game depend on the value of subsequent states.)

	// when calculating value of a state, we also calculate transition 
	// probabilities to states one move further into the game.

	// value and transition probability are all functions of p.

	states := CreateInitialStates()

	for i := MaxBalls - 1; i >= 0; i-- {
		for j := MaxStrikes - 1; j >= 0; j-- {
			stateVal := CalculateStateValue(p, i, j, states)
			states[i][j] = stateVal
		}
	}

	// now every possible state has been assessed.
	// to work out the likelihood of reaching state 
	// balls = 3, strikes = 2, we need to iteratively
	// go through each state

	// we can calculate the transition probabilities from
	// the starting state to every subsequent state.

	states.GetAllTransitionProbs()

	// the solution

	return states[3][2].ReachProb
}
