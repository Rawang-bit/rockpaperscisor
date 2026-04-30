package rps

import "math/rand"

// Round contains the result of one Rock, Paper, Scissors round.
type Round struct {
	Winner         int    `json:"winner"`
	ComputerChoice string `json:"computerChoice"`
	RoundResult    string `json:"roundResult"`
}

const (
	Rock     = 0
	Paper    = 1
	Scissors = 2
)

const (
	PlayerWins   = 1
	ComputerWins = 2
	Draw         = 3
)

var choiceNames = map[int]string{
	Rock:     "ROCK",
	Paper:    "PAPER",
	Scissors: "SCISSORS",
}

// PlayRound compares the player's choice with a random computer choice.
func PlayRound(playerChoice int) Round {
	computerChoice := rand.Intn(3)

	result := Round{
		ComputerChoice: "Computer chose " + choiceNames[computerChoice],
	}

	// Same choices mean the round is a draw.
	if playerChoice == computerChoice {
		result.Winner = Draw
		result.RoundResult = "It's a draw"
		return result
	}

	// In this game, each choice beats the previous choice in the cycle:
	// Paper beats Rock, Scissors beats Paper, and Rock beats Scissors.
	if playerChoice == (computerChoice+1)%3 {
		result.Winner = PlayerWins
		result.RoundResult = "Player wins!"
		return result
	}

	result.Winner = ComputerWins
	result.RoundResult = "Computer wins!"
	return result
}
