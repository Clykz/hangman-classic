package hangmanclassic

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

var words []string            // Store the list of words
var HangmanPositions []string // Store the hangman drawing stages

// Addwords reads words from the file and adds them to the words slice
func Addwords() {
	f, _ := os.Open("words.txt") // Open the words.txt file
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		words = append(words, scanner.Text()) // Add each word to the words slice
	}
}

// LoadHangmanPositions reads the hangman positions from the file and returns them as a slice
func LoadHangmanPositions(filename string) ([]string, error) {
	file, _ := os.Open(filename)
	var positions []string
	var position string
	scanner := bufio.NewScanner(file)
	lineCount := 0
	for scanner.Scan() {
		position += scanner.Text() + "\n"
		lineCount++
		if lineCount == 8 { // 8 lines per hangman stage
			positions = append(positions, position)
			position = ""
			lineCount = 0
		}
	}
	return positions, nil
}

// InitializeWord initializes the word state with underscores
func InitializeWord(word string) []string {
	currentWordState := make([]string, len(word))
	for i := range currentWordState {
		currentWordState[i] = "_"
	}
	return currentWordState
}

// InputUser reads user input from the console
func InputUser() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

// GetRandomWord returns a random word from the words slice
func GetRandomWord() string {
	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(words))
	return words[randomIndex]
}

// FindLetter checks if a letter exists in a word
func FindLetter(word string, letter string) bool {
	for _, char := range word {
		if string(char) == letter {
			return true
		}
	}
	return false
}

// UpdateWord updates the current word state with the guessed letter
func UpdateWord(word string, currentWordState []string, letter string) bool {
	found := false
	for i, char := range word {
		if string(char) == letter {
			currentWordState[i] = letter
			found = true
		}
	}
	return found
}

// Contains checks if a slice contains an item
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// DisplayState displays the current word state, remaining attempts, and guessed letters/words
func DisplayState(currentWordState []string, attempts int, guessedLetters []string, guessedWords []string) {
	fmt.Println("État actuel du mot :", strings.Join(currentWordState, " "))
	fmt.Println("Tentatives restantes :", attempts)
	fmt.Println("Lettres déjà devinées :", strings.Join(guessedLetters, ", "))
	fmt.Println("Mots déjà devinés :", strings.Join(guessedWords, ", "))
}

// CalculateAttemptLoss calculates how many attempts to subtract based on the guessed word length
func CalculateAttemptLoss(guess string) int {
	// Subtract attempts equal to the length of the guessed word
	return len(guess)
}

// HandleLetterGuess handles a letter guess and updates the game state
func HandleLetterGuess(guess string, guessedLetters *[]string, wordToGuess string, currentWordState []string, attempts *int) {
	if Contains(*guessedLetters, guess) {
		fmt.Println("Vous avez déjà deviné cette lettre.")
		return
	}
	*guessedLetters = append(*guessedLetters, guess)
	if UpdateWord(wordToGuess, currentWordState, guess) {
		fmt.Println("Bonne lettre!")
	} else {
		*attempts-- // Subtract one attempt for a wrong letter guess
		fmt.Println("Mauvaise lettre!")
		LoadHangmanPositionsAndDisplay(*attempts) // Call LoadHangmanPositions
	}
}

// HandleWordGuess processes a word guess and updates the state.
func HandleWordGuess(guess string, guessedWords *[]string, wordToGuess string, attempts *int, currentWordState []string) {
	if Contains(*guessedWords, guess) {
		fmt.Println("Vous avez déjà deviné ce mot.")
		return
	}
	*guessedWords = append(*guessedWords, guess)
	if guess == wordToGuess {
		fmt.Println("Félicitations! Vous avez deviné le mot!")
		return
	} else {
		*attempts -= CalculateAttemptLoss(guess) // Subtract attempts based on the word length
		fmt.Println("Mauvais mot!")
		LoadHangmanPositionsAndDisplay(*attempts) // Call LoadHangmanPositions
	}
}

// LoadHangmanPositionsAndDisplay loads the hangman stages and displays the current stage based on attempts
func LoadHangmanPositionsAndDisplay(attempts int) {
	// Ensure HangmanPositions is loaded before use
	if len(HangmanPositions) == 0 {
		var err error
		HangmanPositions, err = LoadHangmanPositions("hangman.txt")
		if err != nil {
			fmt.Println("Erreur de chargement des positions du pendu :", err)
			return
		}
	}

	if len(HangmanPositions) > 10-attempts {
		hangmanPosition := HangmanPositions[10-attempts]
		fmt.Println(hangmanPosition)
	}
}

// DisplayGuesses displays the guessed letters, guessed words, and the current state of the word
func DisplayGuesses(currentWordState []string, attempts int, guessedLetters []string, guessedWords []string) {
	// Display the current word state (e.g., a p p _ _)
	fmt.Println("État actuel du mot :", strings.Join(currentWordState, " "))
	// Display the remaining attempts
	fmt.Println("Tentatives restantes :", attempts)

	// Display guessed letters, if any
	if len(guessedLetters) > 0 {
		fmt.Println("Lettres déjà devinées :", strings.Join(guessedLetters, ", "))
	} else {
		fmt.Println("Aucune lettre devinée encore.")
	}

	// Display guessed words, if any
	if len(guessedWords) > 0 {
		fmt.Println("Mots déjà devinés :", strings.Join(guessedWords, ", "))
	} else {
		fmt.Println("Aucun mot deviné encore.")
	}
}
