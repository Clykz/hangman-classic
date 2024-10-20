package hangmanclassic

import (
	"bufio"
	"log"
	"math/rand"
	"os"
	"time"
	"fmt"
)

var words []string

func addwords() {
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

func random() string {
	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(words))
	return words[randomIndex]
}

const (
	positionHeight = 8 
)

func displayJosePosition(filePath string, attemptsLeft int) {
	startLine := attemptsLeft * positionHeight

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := []rune{}

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	if startLine < 0 || startLine >= len(lines) {
		fmt.Println("Invalid number of attempts. Please provide a number between 0 and 7.")
		return
	}

	for i := startLine; i < startLine+positionHeight && i < len(lines); i++ {
		fmt.Println(lines[i])
	}
}

func main() {
	displayJosePosition("jose_positions.txt", 3)
}
.