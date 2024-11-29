package main

import (
	"fmt"
	"hangmanclassic/hangmanclassic"
	"strings"
)

func main() {
	// Load words and hangman positions
	hangmanclassic.Addwords()
	hangmanclassic.HangmanPositions, _ = hangmanclassic.LoadHangmanPositions("hangman.txt")
	
	// Get a random word to guess
	wordToGuess := hangmanclassic.GetRandomWord()
	
	// Initialize the word state (with underscores)
	currentWordState := hangmanclassic.InitializeWord(wordToGuess)
	currentWordState[0] = string(wordToGuess[0])  // Reveal the first letter of the word
	
	// Track guessed words and letters
	guessedWords := []string{}
	guessedLetters := []string{}
	attempts := 10

	// Game loop
	for attempts > 0 {
		// Display the current game state
		hangmanclassic.DisplayGuesses(currentWordState, attempts, guessedLetters, guessedWords)

		// Prompt the user to guess a letter or a word
		fmt.Print("Devine la lettre ou le mot: ")
		guess := hangmanclassic.InputUser()
		if guess == "" {
			fmt.Println("Veuillez entrer une lettre ou un mot.")
			continue
		}

		// Validate if the input contains only letters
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

		// If the guess is a single letter
		if len(guess) == 1 {
			// Check if the letter has already been guessed
			if hangmanclassic.Contains(guessedLetters, guess) {
				fmt.Println("Vous avez déjà deviné cette lettre.")
				continue
			}
			guessedLetters = append(guessedLetters, guess)

			// Update the current word state
			if hangmanclassic.UpdateWord(wordToGuess, currentWordState, guess) {
				fmt.Println("Bonne lettre!")
			} else {
				attempts--  // Reduce attempts for an incorrect letter guess
				fmt.Println("Mauvaise lettre!")
				if len(hangmanclassic.HangmanPositions) > 10-attempts {
					hangmanPosition := hangmanclassic.HangmanPositions[10-attempts]
					fmt.Println(hangmanPosition)
				}
			}
		} else {
			// If the guess is a word
			if hangmanclassic.Contains(guessedWords, guess) {
				fmt.Println("Vous avez déjà deviné ce mot.")
				continue
			}
			guessedWords = append(guessedWords, guess)

			// Check if the guessed word matches
			if guess == wordToGuess {
				fmt.Println("Félicitations! Vous avez deviné le mot!")
				return
			} else {
				attempts -= hangmanclassic.CalculateAttemptLoss(guess)  // Subtract attempts based on word length
				fmt.Println("Mauvais mot!")
				if len(hangmanclassic.HangmanPositions) > 10-attempts {
					hangmanPosition := hangmanclassic.HangmanPositions[10-attempts]
					fmt.Println(hangmanPosition)
				}
			}
		}

		// Check if the current word state matches the word to guess
		if strings.Join(currentWordState, "") == wordToGuess {
			fmt.Println("Félicitations, vous avez deviné le mot:", wordToGuess)
			return
		}

		// If the player runs out of attempts
		if attempts <= 0 {
			fmt.Println("GAME OVER. Le mot était:", wordToGuess)
			finalHangman := `  +---+
  |   |
  O   |
 /|\  |
 / \  |
      |
=========` // Final position of the hangman
			fmt.Println(finalHangman)
			return
		}
	}
}
