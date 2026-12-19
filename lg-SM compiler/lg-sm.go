package main

import (
	"fmt"
	"io"
	"lgsm/generator"
	"lgsm/parser"
	"log"
	"os"

	"github.com/alexflint/go-arg"
)

type Args struct {
	FileName string `arg:"--filename,required" help:"input file to compile"`
	OutName  string `arg:"--output,required" help:"output file"`
	LogName  string `arg:"--log" help:"compilation log file"`
	IsLibrary bool `arg:"--Libs" help:"compilation is a library"`
	NoRuntime bool `arg:"--NoRuntime" help:"compile with no runtime , useful for library"`
}

var GENERER_CODE = ""

func init_code() {
	Petit_runtime, err := os.ReadFile("runtime/runtime.go")
	if err != nil {
		log.Fatal(err)
	}
	GENERER_CODE = string(Petit_runtime)
}

func main() {
	var args Args
	arg.MustParse(&args)

	// Préparer la sortie console et éventuellement le fichier log.
	var output io.Writer = os.Stdout

	if args.LogName != "" {
		logFile, err := os.Create(args.LogName)
		if err != nil {
			log.Fatal(err)
		}
		defer logFile.Close()

		output = io.MultiWriter(os.Stdout, logFile)
	}

	log.SetOutput(output)

	// Lire le fichier source.
	data, err := os.ReadFile(args.FileName)
	if err != nil {
		log.Fatal(err)
	}

	init_code()
	
	data = []byte(parser.Prepare(string(data)))

	fmt.Fprintln(output, "========== CODE ==========")
	fmt.Fprint(output, string(data))

	// Parser le programme.



	instruction := parser.Parse(string(data))

	if args.IsLibrary{
		instruction[len(instruction) - 1] = parser.BaseInst
	}
	if args.NoRuntime{
		GENERER_CODE = "package main\n"
	}

	for i := 0; i < len(instruction); i++ {
	//	instruction[i].Print(output)
		GENERER_CODE += generator.Transform(instruction[i])
	}

	// Écrire le code généré dans le fichier --output.
	err = os.WriteFile("out/"+args.OutName, []byte(GENERER_CODE), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Fprintln(output, "========== CODE GENERER ==========")
	fmt.Fprintln(output, "Fichier généré :", args.OutName)
}

