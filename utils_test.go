package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParsePlacement(t *testing.T) {
	ships := []int{3, 2, 1}

	t.Run("валидные", func(t *testing.T) {
		for _, in := range []string{
			"3:8 2:15 1:2",    // пример из спеки
			"1:2 2:15 3:8",    // любой порядок
			"3:0 2:4 1:7",     // зазор ровно 1 клетка
			"3:8  2:15   1:2", // лишие пробелы
		} {
			got, err := parsePlacement(in, 20, ships)
			if err != nil {
				t.Errorf("%q: unexpected error: %v", in, err)
				continue
			}
			if want := normalize(in); got != want {
				t.Errorf("%q: got %q, want %q", in, got, want)
			}
		}
	})

	t.Run("невалидные", func(t *testing.T) {
		for _, in := range []string{
			"",                     // пусто
			"3:8 2:15",             // мало кораблей
			"3:8 2:15 1:2 1:19",    // много кораблей
			"3:8 2:15 3:2",         // состав не совпадает: нет двойки
			"4:8 2:15 1:2",         // длины нет в ships
			"3-8 2:15 1:2",         // нет двоеточия
			"3: 2:15 1:2",          // пустая позиция
			"0:8 2:15 1:2",         // нулевая длина
			"-1:8 2:15 1:2",        // отрицательная длина
			"3:18 2:2 1:0",         // за границы поля
			"3:-1 2:15 1:2",        // позиция меньше нуля
			"3:8 3:12 1:2",         // пересечение
			"2:0 2:2 1:19",         // корабли касаются, зазора нет
			"  *     ***    **   ", // строка из звёздочек — сервер отвечает 400
		} {
			if got, err := parsePlacement(in, 20, ships); err == nil {
				t.Errorf("%q: want error, got %q", in, got)
			}
		}
	})
}

// Код и message доходят до вызывающего: §4.5 требует напечатать message целиком.
func TestPostJSONReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"unknown userToken"}`))
	}))
	defer srv.Close()

	_, err := postJSON[StateRequest, StateResponse](&http.Client{}, srv.URL, StateRequest{})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want *APIError, got %T: %v", err, err)
	}
	if apiErr.Code != http.StatusNotFound {
		t.Errorf("code = %d, want %d", apiErr.Code, http.StatusNotFound)
	}
	if apiErr.Message != "unknown userToken" {
		t.Errorf("message = %q, want %q", apiErr.Message, "unknown userToken")
	}
}

func TestPostJSONSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"gameToken":"abc"}`))
	}))
	defer srv.Close()

	answer, err := postJSON[HelloRequest, HelloResponse](&http.Client{}, srv.URL, HelloRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if answer.GameToken != "abc" {
		t.Errorf("gameToken = %q, want %q", answer.GameToken, "abc")
	}
}
