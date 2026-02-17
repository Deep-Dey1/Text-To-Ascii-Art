package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Println("Usage: go run . [OPTIONS] [STRING] [BANNER] || Example: go run . \"test\" standard || Options: --output=, --align=, --color=")
		return
	}

	var styleBanner string
	var outputFile string
	var align string
	var colorName string
	var width int
	var positionalArgs []string

	// Parse all arguments and separate flags from positional args
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]

		if strings.HasPrefix(arg, "--output=") {
			outputFile = arg[9:]
			if outputFile == "" {
				fmt.Println("Missing output name!")
				return
			}
		} else if strings.HasPrefix(arg, "--align=") {
			width, _, _ = getTerminalSize()
			align = arg[8:]
			align = strings.ToLower(align)
			if align == "" {
				fmt.Println("Missing align name!")
				return
			} else {
				switch align {
				case "left", "right", "center", "justify":
				default:
					fmt.Println("Wrong align! (right, left, center, justify)")
					return
				}
			}
		} else if strings.HasPrefix(arg, "--color=") {
			colorName = arg[8:]
			colorName = strings.ToLower(colorName)
			if colorName == "" {
				fmt.Println("Missing color name!")
				return
			}
			if !isValidColor(colorName) {
				fmt.Println("Invalid color! (red, green, blue, yellow, cyan, magenta, white)")
				return
			}
		} else if strings.HasPrefix(arg, "--") {
			fmt.Println("Wrong flag. (--output= || --align= || --color=)")
			return
		} else {
			positionalArgs = append(positionalArgs, arg)
		}
	}

	// Validate flag combinations
	if outputFile != "" && align != "" {
		fmt.Println("Can't use output flag and align flag same time!")
		return
	}

	// Extract string and banner from positional args
	if len(positionalArgs) == 0 {
		fmt.Println("Missing string!")
		return
	}

	argStr := positionalArgs[0]

	if len(positionalArgs) == 1 {
		styleBanner = "standard"
	} else {
		styleBanner = strings.ToLower(positionalArgs[1])
	}

	sepArgs := strings.Split(argStr, "\\n")

	file, err := os.ReadFile(styleBanner + ".txt")
	if err != nil {
		fmt.Println(styleBanner + " banner does not exist.")
		return
	}

	lines := strings.Split(string(file), "\n")
	if align != "" {
		printAsciiArtAlign(sepArgs, lines, align, width, colorName)
	} else if outputFile != "" {
		createdFile, err := os.Create(outputFile)
		if err != nil {
			fmt.Println("Something went wrong while creating output file.")
		}
		printAsciiArtToFile(sepArgs, lines, createdFile)
	} else {
		printAsciiArt(sepArgs, lines, colorName)
	}
}

func printAsciiArtAlign(sentences []string, textFile []string, position string, w int, colorName string) {
	for i, word := range sentences {
		if word == "" {
			if i != 0 {
				fmt.Println()
			}
			continue
		}
		wordCount := 1
		for _, char := range word {
			if char == ' ' {
				wordCount++
			}
		}
		wordLen := 0
		for i := 0; i < len(word); i++ {
			for lineIndex, line := range textFile {
				if lineIndex == (int(word[i])-32)*9+2 {
					wordLen += len(line)
					break
				}
			}
		}
		var spacesForJustify int
		if wordCount == 1 && position == "justify" {
			position = "center"
		} else if wordCount == 1 {
			spacesForJustify = (w - wordLen) / wordCount
		} else {
			spacesForJustify = (w - wordLen) / (wordCount - 1)
		}
		spaces := w/2 - wordLen/2
		for h := 1; h < 9; h++ {
			var lineBuffer strings.Builder
			
			if position == "center" {
				for i := 1; i <= spaces; i++ {
					lineBuffer.WriteString(" ")
				}
			} else if position == "right" {
				for i := 1; i <= spaces*2; i++ {
					lineBuffer.WriteString(" ")
				}
			}
			for i := 0; i < len(word); i++ {
				for lineIndex, line := range textFile {
					if lineIndex == (int(word[i])-32)*9+h {
						if position == "justify" && i != len(word)-1 && word[i] == ' ' {
							lineBuffer.WriteString(line)
							for i := 1; i <= spacesForJustify; i++ {
								lineBuffer.WriteString(" ")
							}
						} else {
							lineBuffer.WriteString(line)
						}
						break
					}
				}
			}
			if position == "center" {
				for i := 1; i <= spaces; i++ {
					lineBuffer.WriteString(" ")
				}
			} else if position == "left" {
				for i := 1; i <= spaces*2; i++ {
					lineBuffer.WriteString(" ")
				}
			}

			printColoredLine(lineBuffer.String(), colorName)
			fmt.Println()
		}
	}
}

func getTerminalSize() (int, int, error) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}

	size := strings.Split(string(out), " ")
	width, err := strconv.Atoi(strings.TrimSpace(size[1]))
	if err != nil {
		return 0, 0, err
	}

	height, err := strconv.Atoi(strings.TrimSpace(size[0]))
	if err != nil {
		return 0, 0, err
	}

	return width, height, nil
}

func printAsciiArtToFile(sentences []string, textFile []string, toFile *os.File) {
	for i, word := range sentences {
		if word == "" {
			if i != 0 {
				_, err := toFile.WriteString("\n")
				if err != nil {
					log.Fatal(err)
				}
			}
			continue
		}
		for h := 1; h < 9; h++ {
			for i := 0; i < len(word); i++ {
				for lineIndex, line := range textFile {
					if lineIndex == (int(word[i])-32)*9+h {
						_, err := toFile.WriteString(line)
						if err != nil {
							log.Fatal(err)
						}
					}
				}
			}
			_, err := toFile.WriteString("\n")
			if err != nil {
				log.Fatal(err)
			}
		}
	}
	_, err := toFile.WriteString("\n")
	if err != nil {
		log.Fatal(err)
	}
}

func printAsciiArt(sentences []string, textFile []string, colorName string) {
	for i, word := range sentences {
		if word == "" {
			if i != 0 {
				fmt.Println()
			}
			continue
		}
		for h := 1; h < 9; h++ {
			var lineBuffer strings.Builder
			for i := 0; i < len(word); i++ {
				for lineIndex, line := range textFile {
					if lineIndex == (int(word[i])-32)*9+h {
						lineBuffer.WriteString(line)
					}
				}
			}
			// Apply color to the entire line at once
			printColoredLine(lineBuffer.String(), colorName)
			fmt.Println()
		}
	}
}

func isValidColor(colorName string) bool {
	validColors := map[string]bool{
		"red":     true,
		"green":   true,
		"blue":    true,
		"yellow":  true,
		"cyan":    true,
		"magenta": true,
		"white":   true,
	}
	return validColors[colorName]
}

func printColoredLine(text string, colorName string) {
	if colorName == "" {
		fmt.Print(text)
		return
	}

	// ANSI color codes
	colorCodes := map[string]string{
		"red":     "\033[31m",
		"green":   "\033[32m",
		"blue":    "\033[34m",
		"yellow":  "\033[33m",
		"cyan":    "\033[36m",
		"magenta": "\033[35m",
		"white":   "\033[37m",
	}

	resetCode := "\033[0m"

	if code, exists := colorCodes[colorName]; exists {
		fmt.Print(code + text + resetCode)
	} else {
		fmt.Print(text)
	}
}

