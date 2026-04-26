package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func fileparser(path string) ([]string, error) {
	// Try opening file
	file, err := os.Open(path)
	if err != nil {
		// File doesn't exist → fetch

		// extract day from "day8.txt"
		base := filepath.Base(path)
		dayStr := strings.TrimSuffix(strings.TrimPrefix(base, "day"), ".txt")

		url := "https://adventofcode.com/2025/day/" + dayStr + "/input"

		// read session cookie
		cookieBytes, err2 := os.ReadFile("session_cookie.txt")
		if err2 != nil {
			return nil, err2
		}
		session := strings.TrimSpace(string(cookieBytes))

		req, err2 := http.NewRequest("GET", url, nil)
		if err2 != nil {
			return nil, err2
		}
		req.Header.Set("Cookie", "session="+session)

		resp, err2 := http.DefaultClient.Do(req)
		if err2 != nil {
			return nil, err2
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("bad status: %s", resp.Status)
		}

		data, err2 := io.ReadAll(resp.Body)
		if err2 != nil {
			return nil, err2
		}

		text := strings.TrimSpace(string(data))

		// write to file
		err2 = os.WriteFile(path, []byte(text), 0644)
		if err2 != nil {
			return nil, err2
		}

		// reopen file normally
		file, err = os.Open(path)
		if err != nil {
			return nil, err
		}
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := make([]string, 0, 64)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}

	return lines, nil
}
