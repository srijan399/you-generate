package main

import (
	"fmt"
	"passwordGenerator/config"
	"passwordGenerator/password"
	"passwordGenerator/utils"

	"github.com/atotto/clipboard"
)

func main() {
	fmt.Printf("P51: Password Generator\n")

	var secret config.PasswordConfig
	fmt.Println("What length are you going for the password? Must be between 8 and 12 characters long.")

	for {
		fmt.Scan(&secret.Length)
		if secret.Length >= 8 && secret.Length <= 12 {
			break
		} else {
			fmt.Println("Invalid length. Must be between 8 & 12 characters. Try again!")
		}
	}

	fmt.Println("Choose Preferences - Select at least 1")
	secret.Uppercase = utils.AskYesNo("Want uppercase?")
	secret.Lowercase = utils.AskYesNo("Want lowercase?")
	secret.Number = utils.AskYesNo("Want numbers?")
	secret.Special = utils.AskYesNo("Want special characters?")

	passcode := config.Password{
		Value:  "",
		Config: secret,
	}

	passcode = password.GeneratePassword(passcode)
	fmt.Printf("\nHey, you can use this password :)\n=============\n%v\n==============\n", passcode.Value)

	clipboard.WriteAll(passcode.Value)
	fmt.Println("Value copied to clipboard!")
}
