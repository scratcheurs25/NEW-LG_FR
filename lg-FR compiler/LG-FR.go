package main

import (
	"fmt"
	"lgfr/generator"
	"lgfr/parser"
	"lgfr/tokenizer"
	"log"
	"os"

	"github.com/alexflint/go-arg"
)

type Args struct {
	DebugAST bool `arg:"--debug-ast" help:"Affiche l'arbre syntaxique LG-FR"`
	FileName string `arg:"--filename,required" help:"input file to compile"`
	OutName  string `arg:"--output,required" help:"output file"`}


func main(){
 	var args Args
	arg.MustParse(&args)

	data , err := os.ReadFile(args.FileName)
	if err != nil{
		log.Fatal(err)
	}

	fmt.Print(string(data))

	TOKENS := tokenizer.TOKENIZE(string(data))

	NODES , err := parser.Parse(TOKENS)
	parser.DebugAST(NODES.Child_Node)

	CODE := generator.Transform(NODES.Child_Node,1024)

	err = os.WriteFile(args.OutName, []byte(CODE), 0644)
	if err != nil {
		log.Fatal(err)
	}


}
