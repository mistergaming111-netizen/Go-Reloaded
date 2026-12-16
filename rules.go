package main

import "strings"

func processText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return text
}

func processLine(line string) string {
	return line
}