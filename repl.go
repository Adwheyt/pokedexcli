package main

import (
	"strings"
)

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	prompt := strings.Fields(output)
	
	return prompt
}

