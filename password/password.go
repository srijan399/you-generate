package password

import (
	"fmt"
	"math/rand/v2"
	"os"
	"passwordGenerator/config"

	"golang.design/x/clipboard"
)

func GeneratePassword(passcode config.Password) config.Password {
	lowercasePool := "abcdefghijklmnopqrstuvwxyz"
	uppercasePool := "ABCDEFGHIJKLMNOPQRSTUVQXYZ"
	specialPool := "%&@#*$"
	numberPool := "0123456789"

	err := clipboard.Init()
	if err != nil {
		panic(err)
	}

	index := 0
	password := []byte{}

	finalPool := ""
	if passcode.Config.Lowercase {
		finalPool += lowercasePool
		password = append(password, lowercasePool[rand.IntN(len(lowercasePool))])
		index++
	}

	if passcode.Config.Uppercase {
		finalPool += uppercasePool
		password = append(password, uppercasePool[rand.IntN(len(uppercasePool))])
		index++
	}

	if passcode.Config.Special {
		finalPool += specialPool
		password = append(password, specialPool[rand.IntN(len(specialPool))])
		index++
	}

	if passcode.Config.Number {
		finalPool += numberPool
		password = append(password, numberPool[rand.IntN(len(numberPool))])
		index++
	}

	if len(finalPool) == 0 {
		fmt.Println("ERROR: No preference selected")
		os.Exit(0)
	}

	fmt.Println("Generating Password...")

	for i := index; i < passcode.Config.Length; i++ {
		randomIndex := rand.IntN(len(finalPool))
		password = append(password, finalPool[randomIndex])
	}

	passcode.Value = string(password)

	passcode.Shuffle()

	return passcode
}
