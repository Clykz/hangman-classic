package hangmanclassic

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

var words []string            
var HangmanPositions []string 

// Addwords lit des mots à partir du fichier words.txt et les ajoute au slice words.
func Addwords() {
	f, _ := os.Open("words.txt") // 
	defer f.Close()             
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		words = append(words, scanner.Text()) 
	}
}
// LoadHangmanPositions lit les positions du pendu à partir d'un fichier et les retourne sous forme de slice.
func LoadHangmanPositions(filename string) ([]string, error) {
	file, _ := os.Open(filename)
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
	return positions, nil
}
// InitializeWord crée un slice représentant l'état actuel du mot, rempli de underscores.
func InitializeWord(word string) []string {
	currentWordState := make([]string, len(word))
	for i := range currentWordState {
		currentWordState[i] = "_"
	}
	return currentWordState
}
// InputUser lit une ligne d'entrée de l'utilisateur.
func InputUser() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}
// GetRandomWord retourne un mot aléatoire du slice words.
func GetRandomWord() string {
	rand.Seed(time.Now().UnixNano())
	randomIndex := rand.Intn(len(words))
	return words[randomIndex]
}
// FindLetter vérifie si une lettre est présente dans un mot donné.
func FindLetter(word string, letter string) bool {
	for _, char := range word {
		if string(char) == letter {
			return true
		}
	}
	return false
}
// UpdateHangmanPosition imprime la position actuelle du pendu en fonction du nombre de tentatives restantes.
func UpdateHangmanPosition(attempts int) {
	positionIndex := 10 - attempts
	if positionIndex < 0 {
		positionIndex = len(HangmanPositions) - 1 
	}
	if positionIndex >= 0 && positionIndex < len(HangmanPositions) {
		fmt.Println(HangmanPositions[positionIndex]) 
	} else {
		fmt.Println("Aucune position trouvée pour cette tentative.")
	}
}
// UpdateWord met à jour l'état actuel du mot avec la lettre devinée si elle existe dans le mot.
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
// Contains vérifie si un slice contient un élément spécifique.
func Contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
// DisplayState affiche l'état actuel du mot et le nombre de tentatives restantes.
func DisplayState(currentWordState []string, attempts int) {
	fmt.Println("État actuel du mot :", strings.Join(currentWordState, " "))
	fmt.Println("Tentatives restantes :", attempts)
}
