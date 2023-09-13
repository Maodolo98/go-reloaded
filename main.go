package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func hexToDecimal(hexStr string) string {
	hexStr = strings.ReplaceAll(hexStr, "(hex)", "")
	decimalValue, err := strconv.ParseInt(hexStr, 16, 64)
	if err != nil {
		return hexStr
	}
	return strconv.FormatInt(decimalValue, 10)
}

func binToDecimal(binStr string) string {
	binStr = strings.ReplaceAll(binStr, "(bin)", "")
	decimalValue, err := strconv.ParseInt(binStr, 2, 64)
	if err != nil {
		return binStr
	}
	return strconv.FormatInt(decimalValue, 10)
}

func processLine(line string) string {
	re := regexp.MustCompile(`\((hex|bin|up|low|cap)(?:, (\d+))?\)`)
	words := strings.Fields(line)
	//modifiedWords := make([]string, 0)

	for i, word := range words {
		match := re.FindStringSubmatch(word)
		if match != nil {
			modifier := match[1]
			switch modifier {
			case "hex":
				words[i-1] = hexToDecimal(words[i-1])

			case "bin":
				words[i-1] = binToDecimal(words[i-1])

			case "up":
				words[i-1] = strings.ToUpper(words[i-1])

			case "low":
				words[i-1] = strings.ToLower(words[i-1])

			case "cap":
				words[i-1] = strings.Title(words[i-1])

			}
		}
		//modifiedWords = append(modifiedWords, word)
	}

	return strings.Join(words, " ")
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// Ouvrir le fichier d'entrée en lecture
	input, err := os.Open(inputFile)
	if err != nil {
		fmt.Println("Erreur lors de l'ouverture du fichier d'entrée:", err)
		return
	}
	defer input.Close()

	// Créer un scanner pour lire le fichier ligne par ligne
	scanner := bufio.NewScanner(input)

	// Ouvrir le fichier de sortie en écriture
	output, err := os.Create(outputFile)
	if err != nil {
		fmt.Println("Erreur lors de la création du fichier de sortie:", err)
		return
	}
	defer output.Close()

	// Parcourir le fichier d'entrée ligne par ligne
	for scanner.Scan() {
		line := scanner.Text()
		modifiedLine := processLine(line)
		// Écrire la ligne modifiée dans le fichier de sortie
		_, err := fmt.Fprintln(output, modifiedLine)
		if err != nil {
			fmt.Println("Erreur lors de l'écriture dans le fichier de sortie:", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Erreur lors de la lecture du fichier d'entrée:", err)
		return
	}

	fmt.Println("Terminé ! Le texte modifié a été écrit dans", outputFile)
}
