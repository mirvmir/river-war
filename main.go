package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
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
	const userToken = "11111111-1111-1111-1111-111111111111"
	gameToken := ""
	baseUrl := "http://localhost:8080"
	cli := http.Client{Timeout: 5 * time.Second}

	answer, err := postJSON[HelloRequest, HelloResponse](&cli, baseUrl+"/hello", HelloRequest{
		UserToken: userToken,
		Bot:       true,
	})
	if err != nil {
		fatal("hello", err)
	}
	fmt.Printf("%#v\n", answer)
	gameToken = answer.GameToken
	fmt.Println("gameToken=" + gameToken)

	// SIGINT/SIGTERM отменяют контекст — выход с кодом 0 (§4.3).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "shutdown: сигнал получен, выходим")
			return
		case <-ticker.C:
			answer, err := postJSON[StateRequest, StateResponse](&cli, baseUrl+"/state", StateRequest{
				UserToken: userToken,
				GameToken: gameToken,
			})
			if err != nil {
				fatal("state", err) // §4.5: упасть с сообщением лучше, чем висеть в цикле
			}
			fmt.Printf("status=%s\n%#v\n", answer.Status, answer)
		}
	}
}
