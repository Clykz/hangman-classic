package hangmanclassic
import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"
)
var words []string
var HangmanPositions []string


func Addwords() {
	f, err := os.Open("words.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		words = append(words, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
func LoadHangmanPositions(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var positions []string
	var position string
	scanner := bufio.NewScanner(file)

	lineCount := 0 
	for scanner.Scan() {
		position += scanner.Text() + "\n"
		lineCount++
		if lineCount == 8 {
			positions = append(positions, position)
			position = "" 
			lineCount = 0 
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return positions, nil
}

func InitializeWord(word string) []string {
	currentWordState := make([]string, len(word))
	for i := range currentWordState {
		currentWordState[i] = "_"
	}
	return currentWordState
}
func InputUser() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}
func GetRandomWord() string {
	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(words))
	return words[randomIndex]
}
func FindLetter(word string, letter string) bool {
	for _, char := range word {
		if string(char) == letter {
			return true
		}
	}
	return false
}
func UpdateHangmanPosition(attempts int) {
	positionIndex := 10 - attempts
	if positionIndex < 0 {
		positionIndex = len(HangmanPositions) - 1 
	}
	if positionIndex >= 0 && positionIndex < len(HangmanPositions) {
		fmt.Println(HangmanPositions[positionIndex]) 
	} else {
		fmt.Println("No position found for this attempt.")
	}
}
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
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
func DisplayState(currentWordState []string, attempts int) {
	fmt.Println("Current word state:", strings.Join(currentWordState, " "))
	fmt.Println("Attempts left:", attempts)
}