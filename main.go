package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// pollInterval — интервал опроса /state (§4.2).
const pollInterval = time.Second

// fatal печатает ошибку в stderr и завершает процесс с кодом 1 (§4.3, §4.5):
// восстановления в цикле нет, поэтому все ошибки равны.
func fatal(stage string, err error) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		fmt.Fprintf(os.Stderr, "%s: сервер %d: %s\n", stage, apiErr.Code, apiErr.Message)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "%s: %v\n", stage, err)
	os.Exit(1)
}

func main() {
	fmt.Println("Hello world!")
	// TODO: токен свой, для игры на чужих контейнерах нужен другой.
	gameToken := ""
	userTokens := [...]string{
		"11111111-1111-1111-1111-111111111111",
		"22222222-2222-4222-8222-222222222222",
	}
	playerFlag := flag.Int("player", 0, "номер игрока (1 или 2)")
	bot := flag.Bool("bot", false, "играть против бота")
	flag.Parse()
	player := *playerFlag
	for player == 0 {
		input, err := getText("Введите номер игрока (1-2):")
		switch {
		case errors.Is(err, io.EOF):
			return
		case err != nil:
			fatal("player", err)
		}
		number, err := strconv.Atoi(input)
		switch {
		case err != nil || number < 1 || number > len(userTokens):
			fmt.Fprintf(os.Stderr, "Номер игрока должен быть от 1 до %d.\n", len(userTokens))
		default:
			player = number
		}
	}
	if player < 1 || player > len(userTokens) {
		fatal("player", fmt.Errorf("номер игрока должен быть от 1 до %d", len(userTokens)))
	}
	userToken := userTokens[player-1]

	baseUrl := "http://localhost:8080"
	cli := http.Client{Timeout: 5 * time.Second}

	answer, err := postJSON[HelloRequest, HelloResponse](&cli, baseUrl+"/hello", HelloRequest{
		UserToken: userToken,
		Bot:       *bot,
	})
	if err != nil {
		fatal("hello", err)
	}
	fmt.Printf("Игрок %d\n", player)
	fmt.Printf("%#v\n", answer)
	gameToken = answer.GameToken
	fmt.Println("gameToken=" + gameToken)

	getState := func() (StateResponse, error) {
		return postJSON[StateRequest, StateResponse](&cli, baseUrl+"/state", StateRequest{
			UserToken: userToken,
			GameToken: gameToken,
		})
	}

	// SIGINT/SIGTERM отменяют контекст — выход с кодом 0 (§4.3).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var strategy Strategy = terminalStrategy{}
	var previousMessage string
	var previousBoards [2]string
	var finished *StateResponse
	var actionErr error
	var actionStage string
game:
	for {
		select {
		case <-ctx.Done():
			break game

		case <-ticker.C:
			answer, err := getState()
			// fmt.Printf("status=%s\n%#v\n", answer.Status, answer)
			if err != nil {
				fatal("state", err)
			}

			var message string
			switch answer.Status {

			case StatusWait:
				message = "Пригласите второго игрока!"

			case StatusPlacement:
				switch answer.IsReady {
				case true:
					message = "Ожидаем расстановку соперника."
				default:
					placement, finalState, err := waitForAction(ctx, ticker.C, getState, strategy.Placement, answer)
					if finalState != nil || err != nil {
						finished, actionErr, actionStage = finalState, err, "placement"
						break game
					}
					_, err = postJSON[PlacementRequest, StateResponse](&cli, baseUrl+"/placement", PlacementRequest{
						UserToken: userToken,
						GameToken: gameToken,
						Placement: placement,
					})
					if err != nil {
						fatal("placement", err)
					}
				}

			case StatusBattle:
				boards := [2]string{answer.OwnBoard, answer.EnemyView}
				switch {
				case boards != previousBoards:
					printBoards(answer)
					previousBoards = boards
				}

				switch answer.YourTurn {
				case false:
					message = "Ожидаем хода соперника."
				default:
					position, finalState, err := waitForAction(ctx, ticker.C, getState, strategy.Shot, answer)
					if finalState != nil || err != nil {
						finished, actionErr, actionStage = finalState, err, "shoot"
						break game
					}
					shot, err := postJSON[ShootRequest, StateResponse](&cli, baseUrl+"/shoot", ShootRequest{
						UserToken: userToken,
						GameToken: gameToken,
						Position:  &position,
					})
					if err != nil {
						fatal("shoot", err)
					}
					switch shot.Result {
					case ResultMiss:
						fmt.Println("Промах.")
					case ResultHit:
						fmt.Println("Попадание.")
					case ResultSunk:
						fmt.Println("Корабль потоплен.")
					}
				}

			case StatusFinished:
				finished = &answer
				break game
			}

			switch {
			case message != "" && message != previousMessage:
				fmt.Println(message)
			}
			previousMessage = message
		}
	}

	switch {
	case finished != nil:
		printBoards(*finished)
		fmt.Println(finished.Message)
	case actionErr == io.EOF:
		return
	case actionErr != nil && !errors.Is(actionErr, context.Canceled):
		fatal(actionStage, actionErr)
	default:
		fmt.Fprintln(os.Stderr, "shutdown")
	}
}

func waitForAction[T any](
	ctx context.Context,
	ticks <-chan time.Time,
	getState func() (StateResponse, error),
	read func(context.Context, StateResponse) (T, error),
	state StateResponse,
) (T, *StateResponse, error) {
	inputCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var value T
	var inputErr error
	done := make(chan struct{})
	go func() {
		value, inputErr = read(inputCtx, state)
		close(done)
	}()

	var zero T
	ready := false
	for !ready {
		select {
		case <-ctx.Done():
			return zero, nil, ctx.Err()
		case <-done:
			if errors.Is(inputErr, io.EOF) {
				return zero, nil, io.EOF
			}
			if inputErr != nil {
				return zero, nil, inputErr
			}
			ready = true
		case <-ticks:
		}

		current, err := getState()
		if err != nil {
			return zero, nil, fmt.Errorf("state: %w", err)
		}
		if current.Status == StatusFinished {
			return zero, &current, nil
		}
	}
	return value, nil, ctx.Err()
}
