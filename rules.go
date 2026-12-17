package main

import (
	//"strconv"
	"strconv"
	"strings"
	"unicode"
)

func processText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = processLine(line)
	}
	return strings.Join(lines, "\n")
}

func processLine(line string) string {
	words := strings.Fields(line)
	return strings.Join(words, " ")
}

func capitalize(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(strings.ToLower(word))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func convertBase(word string, base int) string {
	n, err := strconv.ParseInt(word, base, 64)
	if err != nil {
		return word
	}else {
		return strconv.FormatInt(n, 10)
	}
}

func transform(word, name string) string {
	switch name {
	case "up" :
		return strings.ToUpper(word)
	case "low" :
		return strings.ToLower(word)
	case "cap" :
		return capitalize(word)
	case "hex" :
		return convertBase(word, 16)
	case "bin" :
		return convertBase(word, 2)
	}
	return 
}