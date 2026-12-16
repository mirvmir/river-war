package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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

	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("status code is %d, not %d-Ok", resp.StatusCode, http.StatusOK)
	}

	answerBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}

	var answer Resp
	if err = json.Unmarshal(answerBody, &answer); err != nil {
		return zero, err
	}

	return answer, nil
}

func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func getText(ask string) (string, error) {
	fmt.Println(ask)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return normalize(scanner.Text()), nil
	}

	return "", scanner.Err()
}
