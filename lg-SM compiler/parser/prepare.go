package parser

import (
	"os"
	"strings"
)

func Prepare(text string)string{
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n") // decoupe le text en ligne
	final := ""
	for i , line := range lines{
		if strings.HasPrefix(line, "IMPORT "){
			argument := strings.TrimPrefix(line,"IMPORT ")
			file , err := os.ReadFile(argument + ".sm")
			if err != nil{
				panic(err)
			}
			lines[i] = string(file)
		}
		final = final + lines[i] + "\n"
	}

	return final
}