package main

import (
	"fmt"
	"hangmanclassic/hangmanclassic"
	"strings"
)

func main() {
	hangmanclassic.Addwords()
	attempts := 10
	wordToGuess := hangmanclassic.GetRandomWord()
	currentWordState := hangmanclassic.InitializeWord(wordToGuess)
	guessedLetters := []string{}
	for attempts > 0 {
		hangmanclassic.DisplayState(currentWordState, attempts)

		fmt.Print("Devine la lettre: ")
		letter := hangmanclassic.InputUser()
		if len(letter) != 1 {
			fmt.Println("Veuillez entrer une seule lettre.")
			continue
		}

		if hangmanclassic.FindLetter(strings.Join(guessedLetters, ""), letter) {
			fmt.Println("Vous avez déjà deviné cette lettre.")
			continue
		}

		guessedLetters = append(guessedLetters, letter)
		if hangmanclassic.UpdateWord(wordToGuess, currentWordState, letter) {
			fmt.Println("Bonne lettre!")
		} else {
			attempts--
			fmt.Println("Mauvaise lettre!")
		}
		if strings.Join(currentWordState, "") == wordToGuess {
			fmt.Println("Félicitations, vous avez deviné le mot:", wordToGuess)
			return
		}
		fmt.Println("GAME OVER", wordToGuess)
	}
}
