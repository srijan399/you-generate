package config

import "math/rand/v2"

type PasswordConfig struct {
	Count     int
	Length    int
	Uppercase bool
	Lowercase bool
	Special   bool
	Number    bool
}

type Password struct {
	Config PasswordConfig
	Value  string
}

func (p *Password) Shuffle() {
	length := len(p.Value)

	list := []byte(p.Value)

	for i := 0; i < length; i++ {
		randomIndex := rand.IntN(100) % length

		if i != randomIndex {
			list[i], list[randomIndex] = list[randomIndex], list[i]
		}

		p.Value = string(list)
	}
}
