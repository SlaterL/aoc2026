package internal

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func ReadLinesInt(path string) ([]int, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	out := []int{}
	for _, val := range lines {
		conv, errConv := strconv.Atoi(val)
		if errConv != nil {
			return nil, errConv
		}
		out = append(out, conv)
	}

	return out, nil
}

func ReadSplitSpace(path string) ([]string, error) {
	s, err := ReadString(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(s, " "), nil
}

func ReadString(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := string(content)
	return text, nil
}

func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}
