package main

import (
    "fmt"
    "hangmanclassic/hangmanclassic"
    "strings"
)

// initialisation
func main() {
    hangmanclassic.Addwords()
    hangmanPositions, err := hangmanclassic.LoadHangmanPositions("hangman.txt")
    if err != nil {
        fmt.Println("Erreur lors du chargement des positions de hangman:", err)
        return
    }
    hangmanclassic.HangmanPositions = hangmanPositions
    wordToGuess := hangmanclassic.GetRandomWord()
    currentWordState := hangmanclassic.InitializeWord(wordToGuess)
	currentWordState[0] = string(wordToGuess[0])
    guessedWords := []string{}
    attempts := 10
    for attempts > 0 {
        hangmanclassic.DisplayState(currentWordState, attempts)
        fmt.Print("Devine la lettre ou le mot: ")
        guess := hangmanclassic.InputUser()
		if guess == "" {
            fmt.Println("Veuillez entrer une lettre ou un mot.")
            continue
		}
		valid := true
		for _, char := range guess {
			if !('a' <= char && char <= 'z') && !('A' <= char && char <= 'Z') {
				valid = false
				break
			}
		}
		if !valid {
			fmt.Println("Veuillez entrer uniquement des lettres.")
			continue
		}
        if len(guess) == 1 {
            if hangmanclassic.FindLetter(strings.Join(guessedWords, ""), guess) {
                fmt.Println("Vous avez déjà deviné cette lettre.")
                continue
            }
            guessedWords = append(guessedWords, guess)
            if hangmanclassic.UpdateWord(wordToGuess, currentWordState, guess) {
                fmt.Println("Bonne lettre!")
            } else {
                attempts--
                fmt.Println("Mauvaise lettre!")
                if len(hangmanclassic.HangmanPositions) > 10-attempts {
                    hangmanPosition := hangmanclassic.HangmanPositions[10-attempts]
                    fmt.Println(hangmanPosition)
                }
            }
        } else {
            if hangmanclassic.Contains(guessedWords, guess) {
                fmt.Println("Vous avez déjà deviné ce mot.")
                continue
            }
            guessedWords = append(guessedWords, guess)
            if guess == wordToGuess {
                fmt.Println("Félicitations! Vous avez deviné le mot!")
                return
            } else {
                attempts -= 2
                fmt.Println("Mauvais mot!")
                if len(hangmanclassic.HangmanPositions) > 10-attempts {
                    hangmanPosition := hangmanclassic.HangmanPositions[10-attempts]
                    fmt.Println(hangmanPosition)
                }
            }
        }
        if strings.Join(currentWordState, "") == wordToGuess {
            fmt.Println("Félicitations, vous avez deviné le mot:", wordToGuess)
            return
        }
        if attempts <= 0 {
            fmt.Println("GAME OVER. Le mot était:", wordToGuess)
            finalHangman := `  +---+
  |   |
  O   |
 /|\  |
 / \  |
      |
=========`
            fmt.Println(finalHangman)
            return
        }
    }
}
// boucle principale