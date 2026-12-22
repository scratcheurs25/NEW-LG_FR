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
	TestGenerator bool `arg:"--TestGenerator" help:"compile with the self-host generator file"`
	PACKAGEGO string `arg:"--package" default:"main" help:"set the package of the go output"`
}

var GENERER_CODE = ""

func init_code(args Args) {

	Petit_runtime, err := os.ReadFile("runtime/runtime.Cgo")
	if err != nil {
		log.Fatal(err)
	}
	GENERER_CODE = "package " + args.PACKAGEGO+"\n"
	GENERER_CODE = GENERER_CODE + string(Petit_runtime)
}

func AnyToMemCase(value any) generator.RT_MemCase { // recupere le type d'une variable
    var c generator.RT_MemCase

    switch v := value.(type) {

    case int:
        c.StorageType = generator.TYPE_ENTIER  // si c'est un entier
        c.Value = generator.RT_Int_to_byte(int64(v))

    case int8:
        c.StorageType = generator.TYPE_ENTIER // aussi c'est un entiez de 8bit
        c.Value = generator.RT_Int_to_byte(int64(v))

    case string:
        c.StorageType = generator.TYPE_TEXT // si c'est un text
        c.Value = generator.RT_String_to_byte(v)

    case bool:
        c.StorageType = generator.TYPE_BOOLEEN // si c'est un bool
        c.Value = generator.RT_Bool_to_byte(v)

    case byte:
        c.StorageType = generator.TYPE_CHARATER // si c'est un char
        c.Value = []byte{v}

    case nil:
        c.StorageType = generator.TYPE_NULL // si il y a pas de type

    default:
        panic(fmt.Sprintf("Type Go inconnu : %T", v)) // type inconue
    }

    return c
}

func ParserInstructionToTestGeneratorArgument(i parser.Instruction){

    // Empiler les quatre valeurs
    for j := len(i.Args) - 1; j >= 0; j-- {
        generator.RT_ARG_STACK = append(
            generator.RT_ARG_STACK,
            AnyToMemCase(i.Args[j].Value),
        )
    }

    // Empiler les quatre types des arguments
    for j := len(i.Args) - 1; j >= 0; j-- {
        generator.RT_ARG_STACK = append(
            generator.RT_ARG_STACK,
            AnyToMemCase(i.Args[j].Type),
        )
    }

    // Empiler le type de l'instruction
    generator.RT_ARG_STACK = append(
        generator.RT_ARG_STACK,
        AnyToMemCase(i.Type),
    )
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

	init_code(args)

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

	if args.TestGenerator {
    	generator.RT_Make_Mem(1024) //TAILLE_MEMOIRE 1024
	}
	for _, inst := range instruction{
	//	instruction[i].Print(output)
		if !args.TestGenerator{
			GENERER_CODE += generator.Transform(inst)
			continue
		}
		avant := len(generator.RT_ARG_STACK)

		ParserInstructionToTestGeneratorArgument(inst)

		generator.CSM_Transform() // appeler generator.Transform mais de generator.sm

		if len(generator.RT_ARG_STACK) != avant+1 {
        	log.Fatalf(
            	"Instruction %d : %d résultat(s), 1 attendu",
            	inst.Type,
            	len(generator.RT_ARG_STACK)-avant,
        	)
		}
		resultat := generator.RT_POP(
        	&generator.RT_ARG_STACK,)


    	if resultat.StorageType != generator.TYPE_TEXT {
        	log.Fatal("Le générateur doit retourner un TEXT")
    	}

    	GENERER_CODE += string(resultat.Value)
	}

	// Écrire le code généré dans le fichier --output.
	err = os.WriteFile(args.OutName, []byte(GENERER_CODE), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Fprintln(output, "========== CODE GENERER ==========")
	fmt.Fprintln(output, "Fichier généré :", args.OutName)
}

