package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

func main() {
	fmt.Println("Hello world!")
	userToken := uuid.New().String() // TODO: вставиь случайный UUID https://www.uuidgenerator.net/
	gameToken := ""
	baseUrl := "http://localhost:8080"
	cli := http.Client{Timeout: 5 * time.Second}

	answer, err := postJSON[HelloRequest, HelloResponse](&cli, baseUrl+"/hello", HelloRequest{
		UserToken: userToken,
		Bot:       true,
	})
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("%#v\n", answer)
	gameToken = answer.GameToken
	fmt.Println("gameToken=" + gameToken)

	// пример работы с вводом текста пользователя
	done := false
	for !done {
		s, err := getText("введие done для завершения примера")
		if err != nil {
			fmt.Fprintf(os.Stderr, "user input error:%s\n", err.Error())
			continue
		}
		if s == "done" {
			done = true
			os.Exit(0)
		}
		fmt.Println(`Вы ввели: ` + s + ``)
	}

	// TODO - это будет главный цикл (count надо убрать, там будет другой признак выхода)
	count := 3

	for count > 0 {
		answer, err := postJSON[StateRequest, StateResponse](&cli, baseUrl+"/state", StateRequest{
			UserToken: userToken,
			GameToken: gameToken,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "state error:%s\n", err.Error())
			continue
		}
		fmt.Printf("ans=%#v\n", answer)
		count--
	}

}
