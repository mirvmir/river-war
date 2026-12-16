package main

import "errors"

const (
	StatusWait      = "wait"
	StatusPlacement = "placement"
	StatusBattle    = "battle"
	StatusFinished  = "finished"
)

const (
	ResultMiss = "miss"
	ResultHit  = "hit"
	ResultSunk = "sunk"
)

const (
	MessageWin  = "Вы победили! Все корабли противника уничтожены."
	MessageLose = "Вы проиграли. Все ваши корабли уничтожены."
)

const (
	BoardEmpty   = ' '
	BoardShip    = '*'
	BoardHit     = 'x'
	BoardMiss    = 'o'
	BoardUnknown = '?'
)

var ErrInvalidToken = errors.New("invalid token")

type HelloRequest struct {
	UserToken string `json:"userToken"`
	Bot       bool   `json:"bot,omitempty"`
}

type HelloResponse struct {
	GameToken string `json:"gameToken"`
}

type StateRequest struct {
	UserToken string `json:"userToken"`
	GameToken string `json:"gameToken"`
}

type PlacementRequest struct {
	UserToken string `json:"userToken"`
	GameToken string `json:"gameToken"`
	Placement string `json:"placement"`
}

type ShootRequest struct {
	UserToken string `json:"userToken"`
	GameToken string `json:"gameToken"`
	Position  *int   `json:"position"`
}

type StateResponse struct {
	Status       string `json:"status"`
	GameToken    string `json:"gameToken"`
	FieldSize    int    `json:"fieldSize,omitempty"`
	Ships        []int  `json:"ships,omitempty"`
	IsReady      bool   `json:"isReady"`
	IsEnemyReady bool   `json:"isEnemyReady"`
	YourTurn     bool   `json:"yourTurn"`
	OwnBoard     string `json:"ownBoard,omitempty"`
	EnemyView    string `json:"enemyView,omitempty"`
	Result       string `json:"result,omitempty"`
	WinnerToken  string `json:"winnerToken,omitempty"`
	Message      string `json:"message,omitempty"`
}
