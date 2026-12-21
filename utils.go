package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

func postJSON[Req, Resp any](cli *http.Client, url string, body Req) (Resp, error) {
	var zero Resp
	payload, err := json.Marshal(body)
	if err != nil {
		return zero, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := cli.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()

	answerBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}

	if resp.StatusCode != http.StatusOK {
		return zero, &APIError{Code: resp.StatusCode, Message: errorText(answerBody)}
	}

	var answer Resp
	if err = json.Unmarshal(answerBody, &answer); err != nil {
		return zero, err
	}

	return answer, nil
}

// errorText достаёт message из тела ошибки (§3.6); пустая строка, если тела нет.
func errorText(body []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &e)
	return e.Message
}

func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// parsePlacement разбирает и проверяет расстановку по правилам сервера (§4.6):
// токены длина:позиция в любом порядке, состав кораблей равен ships, корабли не
// пересекаются и не касаются (зазор ≥ 1 клетка). Возвращает нормализованную
// строку для отправки — её можно слать на сервер как есть.
func parsePlacement(input string, fieldSize int, ships []int) (string, error) {
	tokens := strings.Fields(input)
	if len(tokens) != len(ships) {
		return "", fmt.Errorf("число кораблей: нужно %d, получено %d", len(ships), len(tokens))
	}

	board := bytes.Repeat([]byte{'.'}, fieldSize) // '.' — клетка свободна, '*' — занята
	left := slices.Clone(ships)                   // состав кораблей, израсходованный по мере разбора

	for _, tok := range tokens {
		lengthText, posText, ok := strings.Cut(tok, ":")
		if !ok {
			return "", fmt.Errorf("токен %q: ожидается формат длина:позиция", tok)
		}

		length, err := strconv.Atoi(lengthText)
		if err != nil || length <= 0 {
			return "", fmt.Errorf("токен %q: длина — целое число больше нуля", tok)
		}

		pos, err := strconv.Atoi(posText)
		if err != nil || pos < 0 || pos+length > fieldSize {
			return "", fmt.Errorf("токен %q: позиция вне поля 0..%d", tok, fieldSize-length)
		}

		index := slices.Index(left, length)
		if index < 0 {
			return "", fmt.Errorf("токен %q: корабля длиной %s в расстановке нет, нужно %v", tok, lengthText, ships)
		}
		left = slices.Delete(left, index, index+1)

		// Зазор ≥ 1: проверяем клетку слева и справа от корабля, она должна быть свободна.
		for i := max(0, pos-1); i <= min(fieldSize-1, pos+length); i++ {
			if board[i] != '.' {
				return "", fmt.Errorf("токен %q: корабль пересекается с другим или нарушает зазор ≥ 1", tok)
			}
		}
		for i := pos; i < pos+length; i++ {
			board[i] = '*'
		}
	}

	return strings.Join(tokens, " "), nil
}

// stdin один на процесс: новый Scanner на каждый вызов теряет недочитанный буфер stdin.
var stdin = bufio.NewScanner(os.Stdin)

func getText(ask string) (string, error) {
	fmt.Println(ask)
	return readText()
}

func readText() (string, error) {
	if !stdin.Scan() {
		if err := stdin.Err(); err != nil {
			return "", err
		}
		return "", io.EOF // stdin закрыт: вызывающий должен выйти, а не крутиться
	}

	return normalize(stdin.Text()), nil
}

func printBoards(state StateResponse) {
	size := max(len(state.OwnBoard), len(state.EnemyView))
	if size == 0 {
		return
	}

	const indent = "\t\t\t"
	fmt.Print(indent)
	for position := range size {
		if position%10 == 0 {
			fmt.Print(position / 10 % 10)
		} else {
			fmt.Print(" ")
		}
	}
	fmt.Print("\n", indent)
	for position := range size {
		fmt.Print(position % 10)
	}
	fmt.Printf("\n своё поле |%s|\n соперник |%s|\n", state.OwnBoard, state.EnemyView)
}
