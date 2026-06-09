package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AskYesNo(prompt string) bool {
	fmt.Println(prompt)

	var result bool
	reader := bufio.NewReader(os.Stdin)

	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	answer = strings.ToLower(answer)

	switch answer {
	case "":
		result = true
	case "yes":
		result = true
	case "y":
		result = true

	case "no":
		result = false
	case "n":
		result = false
	}

	return result
}
