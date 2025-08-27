package main

import (
	"fmt"
	"slices"
	"strings"
)

func AnalyzeText(text string) {
	cleanedText := strings.Map(cleanSpecial, text)

	words := strings.Split(cleanedText, " ")
	uniqueWords := make(map[string]int)

	for _, w := range words {
		uniqueWords[strings.ToLower(w)]++
	}

	fmt.Println("Количество слов:", len(words))
	fmt.Println("Количество уникальных слов:", len(uniqueWords))

	topWords := getTopWords(uniqueWords, 5)
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", topWords[0], uniqueWords[topWords[0]])

	fmt.Println("Топ-5 самых часто встречающихся слов:")
	for n := range 5 {
		fmt.Printf("\"%s\": %d раз\n", topWords[n], uniqueWords[topWords[n]])
	}
}

func getTopWords(wordMap map[string]int, n int) []string {
	keys := make([]string, 0, len(wordMap))
	for key := range wordMap {
		keys = append(keys, key)
	}

	less := func(a, b string) int {
		return wordMap[b] - wordMap[a]
	}

	slices.SortStableFunc(keys, less)

	return keys[:n]
}

func cleanSpecial(r rune) rune {
	if strings.ContainsRune(",./!?\"", r) {
		return -1
	}

	return r
}
