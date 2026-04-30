package rps

import "math/rand"

type Round struct {
	Winner         int
	ComputerChoice string
	RoundResult    string
}

const (
	ROCK         = 0 //beats scissors. (scissors +1) % 3 = 0
	PAPER        = 1 //beats rock. (rock + 1) % 3 = 1
	SCISSORS     = 2 //beats paper. (paper + 1) % 3 = 2
	PLAYERWINS   = 1 // game result value if player wins
	COMPUTERWINS = 2 // game result value if computer wins
	DRAW         = 3 // game result value if it is draw
)

// returns game result, computer choice, roundresult
func PlayRound(playerValue int) Round {
	// get random value for computer choice
	computerValue := rand.Intn(3)
	computerChoice := ""
	roundResult := ""
	winner := 0
	var result Round

	//check what computer choses
	switch computerValue {
	case ROCK:
		computerChoice = "Computer chose ROCK"
	case PAPER:
		computerChoice = "Computer chose PAPER"
	case SCISSORS:
		computerChoice = "Computer chose SCISSORS"
	default:
		return result
	}

	//check winner

	if playerValue == computerValue {
		roundResult = "It's a draw"
		winner = DRAW //3
	} else if playerValue == (computerValue+1)%3 {
		roundResult = "Player wins!"
		winner = PLAYERWINS //1
	} else {
		roundResult = "Computer wins!"
		winner = COMPUTERWINS //2
	}

	result = Round{Winner: winner, ComputerChoice: computerChoice, RoundResult: roundResult}
	return result

}
