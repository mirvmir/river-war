package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Strategy — кто отвечает за действия игрока (§4.1). Реализация спрашивает
// человека через терминал; цикл (§4.4) про неё ничего не знает.
type Strategy interface {
	// Placement возвращает числовую расстановку вида «3:8 2:15 1:2».
	Placement(ctx context.Context, state StateResponse) (string, error)
	// Shot возвращает позицию выстрела 0..fieldSize-1.
	Shot(ctx context.Context, state StateResponse) (int, error)
}

type terminalStrategy struct{}

type inputResult struct {
	text string
	err  error
}

func readAction(ctx context.Context, started time.Time) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	clock := time.NewTicker(5 * time.Second)
	defer clock.Stop()

	result := make(chan inputResult, 1)
	go func() {
		text, err := readText()
		result <- inputResult{text: text, err: err}
	}()

	for {
		select {
		case input := <-result:
			return input.text, input.err
		case <-clock.C:
			if err := ctx.Err(); err != nil {
				return "", err
			}
			// fmt.Printf("%d с\n", time.Since(started)/time.Second)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

func (terminalStrategy) Placement(ctx context.Context, state StateResponse) (string, error) {
	if state.FieldSize <= 0 {
		return "", fmt.Errorf("сервер не вернул размер поля")
	}

	fmt.Printf("Расставьте корабли %v. Введите длина:позиция (поле 0-%d):\n", state.Ships, state.FieldSize-1)
	fmt.Println("часики тикают, прошло: \n0 с")
	started := time.Now()
	for {
		input, err := readAction(ctx, started)
		if err != nil {
			return "", fmt.Errorf("чтение расстановки: %w", err)
		}
		placement, err := parsePlacement(input, state.FieldSize, state.Ships)
		if err == nil {
			return placement, nil
		}
		fmt.Fprintln(os.Stderr, err)
	}
}

func (terminalStrategy) Shot(ctx context.Context, state StateResponse) (int, error) {
	size := len(state.EnemyView)
	if size == 0 {
		return 0, fmt.Errorf("сервер не вернул поле соперника")
	}

	fmt.Printf("Ваш ход. Введите позицию выстрела (0-%d):\n", size-1)
	fmt.Println("часики тикают, прошло: \n0 с")
	started := time.Now()
	for {
		input, err := readAction(ctx, started)
		if err != nil {
			return 0, fmt.Errorf("чтение позиции: %w", err)
		}
		position, err := strconv.Atoi(input)
		switch {
		case err != nil || position < 0 || position >= size:
			fmt.Fprintf(os.Stderr, "Введите целую позицию от 0 до %d.\n", size-1)
		case state.EnemyView[position] != BoardUnknown:
			fmt.Fprintln(os.Stderr, "По этой клетке уже стреляли.")
		default:
			return position, nil
		}
	}
}
