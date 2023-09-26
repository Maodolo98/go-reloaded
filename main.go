package main

import (
	"bufio"
	"fmt"
	"os"

	//"regexp"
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
	//re := regexp.MustCompile(`\((hex|bin|up|low|cap)(?:, (\d+))?\)`)
	words := strings.Fields(line)
	//modifiedWords := make([]string, 0)
	for i := 0; i < len(words); i++ {
		//match := re.FindStringSubmatch(word)
		//if len(match) == 3 {
		//fmt.Println(match[1])
		//modifier := match[1]
		switch words[i] {
		case "(hex)":
			if i > 0 && i <= len(words)-1 {
				words[i-1] = hexToDecimal(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
			if i == 0 && words[i] == "(hex)" {
				words[i] = ""
			}

		case "(bin)":
			if i > 0 && i <= len(words)-1 {
				words[i-1] = binToDecimal(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
			if i == 0 && words[i] == "(bin)" {
				words[i] = ""
			}

		case "(up)":
			if i > 0 && i <= len(words)-1 {
				words[i-1] = strings.ToUpper(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
			if i == 0 && words[i] == "(up)" {
				words[i] = ""
			}

		case "(low)":
			if i > 0 && i <= len(words)-1 {
				words[i-1] = strings.ToLower(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
			if i == 0 && words[i] == "(low)" {
				words[i] = ""
			}

		case "(cap)":
			if i > 0 && i <= len(words)-1 {
				words[i-1] = strings.ToLower(words[i-1])
				words[i-1] = strings.Title(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			}
			if i == 0 && words[i] == "(cap)" {
				words[i] = ""
			}

		case "(up,":

			if i+1 < len(words) && (strings.HasSuffix(words[i+1], ")") || strings.HasSuffix(words[i+1], ").")) {
				//if (words[i+1][:len(words[i+1])]) == ")" {
				num, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				if num > i {
					num = i
				}
				for j := 1; j <= num; j++ {
					words[i-j] = strings.ToUpper(words[i-j])
				}
				words = append(words[:i], words[i+2:]...)
				//}

			}

		case "(low,":
			if i+1 < len(words) && (strings.HasSuffix(words[i+1], ")") || strings.HasSuffix(words[i+1], ").")) {

				num, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				if num > i {
					num = i
					fmt.Println(i)
				}
				for j := 1; j <= num; j++ {
					words[i-j] = strings.ToLower(words[i-j])
				}
				words = append(words[:i], words[i+2:]...)

			}
		case "(cap,":
			if i+1 < len(words) && (strings.HasSuffix(words[i+1], ")") || strings.HasSuffix(words[i+1], ").")) {
				num, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				if num > i {
					num = i
				}
				for j := 1; j <= num; j++ {
					words[i-j] = strings.ToLower(words[i-j])
					words[i-j] = strings.Title(words[i-j])
				}
				words = append(words[:i], words[i+2:]...)

			}
		}

	}

	return strings.Join(words, " ")
}

func fixPonctuation(text string) string {
	fixes := []struct {
		from string
		to   string
	}{
		{":", ": "},
		{",", ", "},
		{";", "; "},
		{".", ". "},
		{"!", "! "},
		{"?", "? "},
		{" :", ": "},
		{" ,", ", "},
		{" ;", "; "},
		{" .", ". "},
		{" !", "! "},
		{" ?", "? "},
		{",,", ", "},
		{" )", ") "},
		{"(", " ("},
		{"( ", " ("},
		{"))", ") )"},
		{"((", "( ("},
		{").", ") ."},
		{"),", ") ,"},
		{"):", ") :"},
		{")?", ") ?"},
		{")!", ") !"},
		{");", ") ;"},
		{". '", ".'"},
		{". ''", ".' '"},
		//{" '", "'"},
	}
	for _, f := range fixes {
		text = strings.Replace(text, f.from, f.to, -1)
	}
	list := strings.Fields(text)
	text = strings.Join(list, " ")
	ponctuations := []string{".", ",", ":", ";", "!", "?"}
	for _, punc := range ponctuations {
		for strings.Contains(text, punc+" "+punc) {
			text = strings.Replace(text, punc+" "+punc, punc+punc, -1)
		}

	}
	return strings.TrimSpace(text)
}

/* func ponctuationMark(s string) string {
	//re := regexp.MustCompile(`'(\s*([^']+s?)\s*)'`)
	re := regexp.MustCompile(` '(.*?)' `)
	result := re.ReplaceAllString(s, " '$1' ")
	res := strings.Fields(result)
	return strings.Join(res, " ")
} */

func ponctuationMark(ss string) string {
	var count int
	tab := strings.Fields(ss)
	for i := 0; i < len(tab); i++ {
		if tab[i] == "'" {
			count++
			if count%2 == 1 && i != len(tab)-1 {
				tab[i+1] = "'" + tab[i+1]
				tab[i] = ""
			} else if count%2 == 0 && i > 0 {
				tab[i-1] = tab[i-1] + "'"
				tab[i] = ""
			}
		}
	}
	return strings.Join(tab, " ")
}

func replaceAWithAn(input string) string {
	words := strings.Fields(input)
	var resultWords []string

	for i := 0; i < len(words); i++ {
		word := words[i]
		if word == "a" {
			if i+1 < len(words) {
				nextWord := words[i+1]
				if startsWithVowelOrH(nextWord) {
					word = "an"
				}
			}
		}
		if word == "A" {
			if i+1 < len(words) {
				nextWord := words[i+1]
				if startsWithVowelOrH(nextWord) {
					word = "An"
				}
			}
		}
		resultWords = append(resultWords, word)
	}

	return strings.Join(resultWords, " ")
}

func startsWithVowelOrH(word string) bool {
	firstChar := strings.ToLower(word[:1])
	return firstChar == "a" || firstChar == "e" || firstChar == "i" || firstChar == "o" || firstChar == "u" || firstChar == "h"
}

func lireFichier(inputFile, outputFile string) {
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
		modd := fixPonctuation(line)
		moddd := fixPonctuation(modd)
		modifiedLine := processLine(moddd)

		modif := fixPonctuation(modifiedLine)
		modifiedl := processLine(modif)
		modifie := processLine(modifiedl)
		//modifi := ponctuationMark(modifie)
		mod := replaceAWithAn(modifie)
		mao := fixPonctuation(mod)
		ma := processLine(mao)
		maoo := fixPonctuation(ma)
		maaa := processLine(maoo)
		mal := ponctuationMark(maaa)

		// Écrire la ligne modifiée dans le fichier de sortie
		_, err := fmt.Fprintln(output, mal)
		if err != nil {
			fmt.Println("Erreur lors de l'écriture dans le fichier de sortie:", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Erreur lors de la lecture du fichier d'entrée:", err)
		return
	}

}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go input.txt output.txt")
		return
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]
	lireFichier(inputFile, outputFile)
	//lireFichier(outputFile, inputFile)
	//lireFichier(inputFile, outputFile)
	//str := processLine("maodo (up) (low) (cap)")
	fmt.Println("Terminé ! Le texte modifié a été écrit dans")
}
