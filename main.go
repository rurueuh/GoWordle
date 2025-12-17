package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
)

func wordPatter(word string, targetWorld string) []int {
	if strings.Compare(word, targetWorld) == 0 {
		return []int{0, 0, 0, 0, 0}
	}

	pattern := []int{}
	for i := range 5 {
		find := false
		if word[i] == targetWorld[i] {
			pattern = append(pattern, int(GREEN))
			find = true
			continue
		}
		for k := range 5 {
			if word[i] == targetWorld[k] {
				pattern = append(pattern, int(YELLOW))
				find = true
				break
			}
		}
		if !find {
			pattern = append(pattern, 0)
		}
	}

	return pattern
}

func getWordList() ([]string, error) {
	path := "wordlist.txt"

	rawData, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	rawData = bytes.ToUpper(rawData)

	sliceData := strings.Split(string(rawData), "\n")
	for _, v := range sliceData {
		if len(v) != 5 {
			return nil, fmt.Errorf("error len in wordlist %s", v)
		}
	}
	return sliceData, nil
}

func printPattern(pattern [][]int) {
	for _, v := range pattern {
		fmt.Println(v)
	}
}

func findWord(targetpattern [][]int, currentWord string) [6][]string {

	wordlist, err := getWordList()
	if err != nil {
		fmt.Println(err)
	}
	wordAvailable := [6][]string{}

	if len(currentWord) != 5 {
		fmt.Println("bad word of day len")
		return [6][]string{}
	}
	for i := range 6 {
		for _, w := range wordlist {
			wordPatter := wordPatter(w, currentWord)
			if slices.Equal(wordPatter, targetpattern[i]) {
				wordAvailable[i] = append(wordAvailable[i], w)
			}
		}
		// fmt.Printf("%d ", i)
		// fmt.Println(wordAvailable[i])
	}
	return wordAvailable
}
