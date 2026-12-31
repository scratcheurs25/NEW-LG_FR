package parser

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// transform code to instruction

const(
	ARGS_TYPE_ADDRESS = 1
	ARGS_TYPE_PRO_ADDRESS_LIBRE = 2
	ARGS_TYPE_TYPE = 3
	ARGS_TYPE_NAME = 4
	ARGS_TYPE_VALEUR_ENTIER = 5
	ARGS_TYPE_VALEUR_TEXT = 6
	ARGS_TYPE_CONST = 7
	ARGS_TYPE_VALEUR_CARATERE = 8
	ARGS_TYPE_BOOLEEN = 9
	ARGS_TYPE_IMMEDIATE = 10
	ARGS_TYPE_LOCAL = 11

	INSTRUCTION_CONST = 1
	INSTRUCTION_TYPE = 2
	INSTRUCTION_METTRE = 3
	INSTRUCTION_AFFICHER = 4
	INSTRUCTION_IMPRIMER = 5
	INSTRUCTION_CONDITION_SUPERIEURE = 6
	INSTRUCTION_CONDITION_INFERIEURE = 7
	INSTRUCTION_BOOLEEN_ET = 8
	INSTRUCTION_BOOLEEN_NON = 9
	INSTRUCTION_BOOLEEN_OU = 10
	INSTRUCTION_AJOUTER = 11
	INSTRUCTION_SOUSTRAIRE = 12
	INSTRUCTION_MULTIPLIER = 13
	INSTRUCTION_DIVISER_ENTIER = 14
	INSTRUCTION_MEMSIZE = 15
	INSTRUCTION_FONC = 16
	INSTRUCTION_RETOUR = 17
	INSTRUCTION_CONDITION_EGAL = 18
	INSTRUCTION_SI = 19
	INSTRUCTION_SINON = 20
	INSTRUCTION_FIN = 21
	INSTRUCTION_CARATERE = 22
	INSTRUCTION_EXECUTER = 23
	INSTRUCTION_EMPILER_ARGUMENT = 24
	INSTRUCTION_DEPILER_ARGUMENT = 25
	INSTRUCTION_EMPILER = 26
	INSTRUCTION_DEPILER = 27
	INSTRUCTION_ALLOUER = 28
	INSTRUCTION_LIBERER = 29
	INSTRUCTION_CONVERTIRE = 30
	INSTRUCTION_REPETER = 31
	INSTRUCTION_POUR= 32
	INSTRUCTION_EXECUTION = 33
	EOF = 34
	INSTRUCTION_SAUT = 35
	INSTRUCTION_COPIER = 36
	INSTRUCTION_ENTRER = 37
	INSTRUCTION_METTRE_LISTE = 38
	INSTRUCTION_RECUPERER_LISTE = 39
	INSTRUCTION_GOFUNC = 40
	INSTRUCTION_LIRE = 41
	INSTRUCTION_EFFACER = 42
	INSTRUCTION_ECRIRE = 43
	INSTRUCTION_FUSIONER = 44
	INSTRUCTION_LONGUEUR = 45
	INSTRUCTION_PORTION = 46
	INSTRUCTION_LIBERATION = 47
	INSTRUCTION_OBTENIR_TYPE = 48
	INSTRUCTION_QUITTER = 49
	INSTRUCTION_AUTREMENT = 50
	INSTRUCTION_LOCAL = 51
	INSTRUCTION_LOCAL_VAR = 52
	INSTRUCTION_CAS = 53
	INSTRUCTION_DEFAUT = 54

	TYPE_NULL int8 = 0
	TYPE_ENTIER int8 = 1
	TYPE_CHARATER int8 = 2
	TYPE_BOOLEEN int8 = 3
	TYPE_TEXT int8 = 4
	TYPE_LIST int8 = 5
)


type Argument struct{
	Type int
	Value any

}

type Instruction struct{
	Type int
	Args [4]Argument
	LineNumber int
	SourceLine string

}

var(

	BaseArgs = [4]Argument{
			{
				Type: 0,
				Value: 0,
			},{
				Type: 0,
				Value: 0,
			},{
				Type: 0,
				Value: 0,
			},
			{
				Type: 0,
				Value: 0,
			},
		}
	BaseArg = Argument{
				Type: 0,
				Value: 0,
			}
	BaseInst = Instruction{
		Type:0,
		Args: BaseArgs,
	}
)

func GetInstructionName(t int) string { // debug
    switch t {
    case INSTRUCTION_CONST: return "CONST"
    case INSTRUCTION_TYPE: return "TYPE"
    case INSTRUCTION_METTRE: return "METTRE"
    case INSTRUCTION_AFFICHER: return "AFFICHER"
    case INSTRUCTION_IMPRIMER: return "IMPRIMER"
    case INSTRUCTION_CONDITION_SUPERIEURE: return "CONDITION_SUPERIEURE"
    case INSTRUCTION_CONDITION_INFERIEURE: return "CONDITION_INFERIEURE"
    case INSTRUCTION_BOOLEEN_ET: return "BOOLEEN_ET"
    case INSTRUCTION_BOOLEEN_NON: return "BOOLEEN_NON"
    case INSTRUCTION_BOOLEEN_OU: return "BOOLEEN_OU"
    case INSTRUCTION_AJOUTER: return "AJOUTER"
    case INSTRUCTION_SOUSTRAIRE: return "SOUSTRAIRE"
    case INSTRUCTION_MULTIPLIER: return "MULTIPLIER"
    case INSTRUCTION_DIVISER_ENTIER: return "DIVISER_ENTIER"
    case INSTRUCTION_MEMSIZE: return "MEMSIZE"
    case INSTRUCTION_FONC: return "FONC"
    case INSTRUCTION_RETOUR: return "RETOUR"
    case INSTRUCTION_CONDITION_EGAL: return "CONDITION_EGAL"
    case INSTRUCTION_SI: return "SI"
    case INSTRUCTION_SINON: return "SINON"
    case INSTRUCTION_FIN: return "FIN"
    case INSTRUCTION_CARATERE: return "CARATERE"
    case INSTRUCTION_EXECUTER: return "EXECUTER"
    case INSTRUCTION_EMPILER_ARGUMENT: return "EMPILER_ARGUMENT"
    case INSTRUCTION_DEPILER_ARGUMENT: return "DEPILER_ARGUMENT"
    case INSTRUCTION_EMPILER: return "EMPILER"
    case INSTRUCTION_DEPILER: return "DEPILER"
    case INSTRUCTION_ALLOUER: return "ALLOUER"
    case INSTRUCTION_LIBERER: return "LIBERER"
    case INSTRUCTION_CONVERTIRE: return "CONVERTIRE"
    case INSTRUCTION_REPETER: return "REPETER"
    case INSTRUCTION_POUR: return "POUR"
	case INSTRUCTION_EXECUTION: return "EXECUTION"
	case EOF: return "end of file"
	case INSTRUCTION_SAUT: return "SAUT"
	case INSTRUCTION_COPIER: return "COPIER"
	case INSTRUCTION_ENTRER : return "ENTRER"
	case INSTRUCTION_RECUPERER_LISTE : return "RECUPERER_LISTE"
	case INSTRUCTION_METTRE_LISTE: return "METTRE_LISTE"
	case INSTRUCTION_GOFUNC: return "FONCTION GO"
	case INSTRUCTION_EFFACER : return "EFFACER"
	case INSTRUCTION_LIRE : return "LIRE"
	case INSTRUCTION_ECRIRE : return "ECRIRE"
	case INSTRUCTION_FUSIONER : return "FUSIONER"
	case INSTRUCTION_LONGUEUR : return "LONGEUR"
	case INSTRUCTION_PORTION: return "PORTION"
	case INSTRUCTION_LIBERATION : return "LIBERATION"
	case INSTRUCTION_OBTENIR_TYPE : return "OBTENIR_TYPE"
	case INSTRUCTION_QUITTER : return "QUITTER"
	case INSTRUCTION_AUTREMENT : return "AUTREMENT"
	case INSTRUCTION_LOCAL : return  "LOCAL"
	case INSTRUCTION_LOCAL_VAR : return "LOCAL VAR"
	case INSTRUCTION_CAS : return "CAS"
	case INSTRUCTION_DEFAUT : return "DEFAUT"
    default: return "UNKNOWN"
    }
}

func GetArgumentName(t int) string { //debug
    switch t {
    case ARGS_TYPE_ADDRESS: return "ADDRESS"
    case ARGS_TYPE_PRO_ADDRESS_LIBRE: return "PRO_ADDRESS_LIBRE"
    case ARGS_TYPE_TYPE: return "TYPE"
    case ARGS_TYPE_NAME: return "NAME"
    case ARGS_TYPE_VALEUR_ENTIER: return "VALEUR_ENTIER"
    case ARGS_TYPE_VALEUR_TEXT: return "VALEUR_TEXT"
    case ARGS_TYPE_CONST: return "CONST"
    case ARGS_TYPE_VALEUR_CARATERE: return "VALEUR_CARATERE"
    case ARGS_TYPE_BOOLEEN: return "BOOLEEN"
	case ARGS_TYPE_IMMEDIATE : return "IMMEDIATE"
    default: return "UNKNOWN"
    }
}


func (i *Instruction) Print(w io.Writer) { //debug
    fmt.Fprintln(w,"\n========== INSTRUCTION ==========")
    fmt.Fprintf(w,"Type : %s (%d)\n", GetInstructionName(i.Type), i.Type)

    for index, arg := range i.Args {
        fmt.Fprintf(w,"\nArgument %d :\n", index+1)
        fmt.Fprintf(w,"  Type  : %s (%d)\n", GetArgumentName(arg.Type), arg.Type)
        fmt.Fprintf(w,"  Value : %#v\n", arg.Value)
        fmt.Fprintf(w,"  GoType: %T\n", arg.Value)
    }

    fmt.Fprintln(w,"=================================")
}



func GetTypeType(word string)Argument{
	switch word{
		case "ENTIER":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_ENTIER,
			}
		case "BOOLEEN":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_BOOLEEN,
			}
		case "TEXT":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_TEXT,
			}
		case "CARATERE":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_CHARATER,
			}
		case "LISTE":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_LIST,
			}
		case "NULL":
			return Argument{
				Type: ARGS_TYPE_TYPE,
				Value: TYPE_NULL,
			}

	}
	return BaseArg
}

func GetConstType(word string) (bool , Argument){
			if strings.HasPrefix(word,"@"){
				return true , Argument{
					Type: ARGS_TYPE_CONST,
					Value: strings.TrimPrefix(word, "@"),
				}
			}

			if strings.HasPrefix(word,"/"){
				return true , Argument{
					Type: ARGS_TYPE_LOCAL,
					Value: strings.TrimPrefix(word, "/"),
				}
			}
			return false , BaseArg

}

func GetAdress(word string)(Argument){

	isConst , arg := GetConstType(word)// test si le dezième mot et un const
			if isConst{
				return arg
			}else if strings.HasPrefix(word,"#"){

				word = strings.TrimPrefix(word, "#")

				return Argument{
					Type : ARGS_TYPE_IMMEDIATE,
					Value: GetValue(word).Value,
				}
			}else{
				number , err := strconv.Atoi(word)

				if err != nil {
    				fmt.Println("Erreur de conversion :", err)
    				return BaseArg
				}

				return  Argument{
					Type: ARGS_TYPE_ADDRESS,
					Value: number,
				}
			}
}



func GetNumber(word string)(Argument){
	number , err := strconv.Atoi(word)

			if err != nil {
    			fmt.Println("Erreur de conversion :", err)
    			return BaseArg
			}

			return  Argument{
				Type: ARGS_TYPE_VALEUR_ENTIER,
				Value: number,
			}
}

func GetValue(word string)(Argument){
	number , err := strconv.Atoi(word)

			if err != nil {
    			// n'est pas un nombre

				if strings.HasPrefix(word,"<") && strings.HasSuffix(word,">"){//c'est un text
					text := strings.TrimPrefix(strings.TrimSuffix(word,">"), "<") // remplace <hello world> par "hello world"

					// Remplace <hello world> par "hello world"
					// Les caractères \n sont interprétés comme des sauts de ligne.
					text = strings.ReplaceAll(text, `\n`, "\n") // `\n` correspond au carater \n et "\n" correspond au saut de ligne

					return Argument{
    					Type:  ARGS_TYPE_VALEUR_TEXT,
    					Value: text,
					}

				}else if strings.HasPrefix(word,"'") && strings.HasSuffix(word,"'"){//c'est un caratere
					if len(word) < 3{
						return BaseArg
					}
					return Argument{
						Type : ARGS_TYPE_VALEUR_CARATERE,
						Value: byte(strings.TrimPrefix(strings.TrimSuffix(word,"'"), "'")[0]), // remplace 'A' par Byte('A'),
					}

				}else{//sinon bool
					if (word == "vrais"){
						return Argument{
							Type: ARGS_TYPE_BOOLEEN,
							Value: true,
						}
					}else if (word == "faux"){
						return Argument{
							Type: ARGS_TYPE_BOOLEEN,
							Value: false,
						}
					}else{
						return BaseArg
					}

				}
			}

			return  Argument{
				Type: ARGS_TYPE_VALEUR_ENTIER,
				Value: number,
			}


}

func SplitLine(line string) []string { // générer par IA mais commenter et ammeliorer par moi
    var parts []string // les parties
    var current strings.Builder // permet de faire un string modifiable par WriteRune ou autre
    insideBrackets := false // variable qui dit si on est entre <>
	insideGillmet := false // variable qui dit si on est entre ''


    for _, char := range line { // regarde tout les caratere d'une line et le store dans char
        switch char { // pour chaque char
        case '<': // si il y a un <
			if !insideGillmet{
            	insideBrackets = true // on est entre <>

			}
			current.WriteRune(char) // ecrire le caratere
        case '>': // si il y a un >
			if !insideGillmet{
            	insideBrackets = false // on est plus entre <>
			}
			current.WriteRune(char) // ecrire le caratere
		case '\'':
			if !insideBrackets{
				insideGillmet = !insideGillmet
			}
			current.WriteRune(char)
        case ' ', '\t': // si il y a un espace
            if insideBrackets || insideGillmet{ // si on est dans des <>
                current.WriteRune(char) // alors ecrire le caratere
            } else if current.Len() > 0 { // sinon si curent n'est pas vide
                parts = append(parts, current.String())  // créer une part
                current.Reset() // reinitalise le string current
            }

        default: // si autre caratere
            current.WriteRune(char) // juste ecrire
        }
    }
	// après la boucle
    if current.Len() > 0 { // si il y a un current actuelle
        parts = append(parts, current.String()) // l'écrire a part
    }

    return parts // evoyer part
}

func MATH_EXPRETION(parts []string)(Argument, Argument , Argument,error){
	if len(parts) < 4{
				fmt.Println("Erreur : argument manquant")
				return BaseArg,BaseArg,BaseArg , errors.New("pas assez d'argument")
	}
	return GetAdress(parts[1]), GetAdress(parts[2]), GetAdress(parts[3]) , nil
}


func line_to_instruction(line string)Instruction{

	parts := SplitLine(line) // split avec les espace mais pas ceux entre <>

	if len(parts) == 0 {
    	return BaseInst
	}

	KEYWORD := parts[0]

	if strings.HasPrefix(KEYWORD, "//") {
 		  return BaseInst
	}




	 if strings.HasPrefix(KEYWORD, "@") {

		if len(parts) < 2 { // verifie le nombre d'argument
    		fmt.Println("Erreur : argument manquant")
    		return BaseInst
		}


        KEYWORD = strings.TrimPrefix(KEYWORD, "@")
		// for the @name PRO_ADDRESSE_LIBRE case
		if (parts[1] == "PRO_ADDRESSE_LIBRE"){
			return Instruction{
				Type: INSTRUCTION_CONST,
				Args: [4]Argument{
					{
						ARGS_TYPE_NAME,
						KEYWORD,
					},
					{
						ARGS_TYPE_PRO_ADDRESS_LIBRE,
						nil,
					},
					BaseArg,
					BaseArg,
				},
			}
		}


		number, err := strconv.Atoi(parts[1])

		if err != nil {
    		fmt.Println("Erreur de conversion :", err)
    		return BaseInst
		}

		return Instruction{
			Type: INSTRUCTION_CONST,
			Args: [4]Argument{
				{
					ARGS_TYPE_NAME,
					KEYWORD,
				},
				{
					ARGS_TYPE_ADDRESS,
					number,
				},BaseArg,
				BaseArg,

			},
		}
    }

 	if strings.HasPrefix(KEYWORD, "/") {

		if len(parts) < 2 { // verifie le nombre d'argument
    		fmt.Println("Erreur : argument manquant")
    		return BaseInst
		}


        KEYWORD = strings.TrimPrefix(KEYWORD, "/")
		// for the /name PRO_ADDRESSE_LIBRE case
		if (parts[1] == "PRO_ADDRESSE_LIBRE"){
			return Instruction{
				Type: INSTRUCTION_LOCAL_VAR,
				Args: [4]Argument{
					{
						ARGS_TYPE_NAME,
						KEYWORD,
					},
					{
						ARGS_TYPE_PRO_ADDRESS_LIBRE,
						nil,
					},
					BaseArg,
					BaseArg,
				},
			}
		}


		number, err := strconv.Atoi(parts[1])

		if err != nil {
    		fmt.Println("Erreur de conversion :", err)
    		return BaseInst
		}

		return Instruction{
			Type: INSTRUCTION_LOCAL_VAR,
			Args: [4]Argument{
				{
					ARGS_TYPE_NAME,
					KEYWORD,
				},
				{
					ARGS_TYPE_ADDRESS,
					number,
				},BaseArg,
				BaseArg,

			},
		}
    }


	Type := BaseInst.Type
	argumentA := BaseArg
	argumentB := BaseArg
	argumentC := BaseArg
	argumentD := BaseArg
	err := errors.New("")
	switch KEYWORD{
		case "TYPE":
			if len(parts) < 3 { // verifie le nombre d'argument
    			fmt.Println("Erreur : argument manquant")
    			return BaseInst
			}
			Type = INSTRUCTION_TYPE
			argumentA = GetAdress(parts[1])

			argumentB = GetTypeType(parts[2])
		case "METTRE":
			if len(parts) < 3 { // verifie le nombre d'argument
    			fmt.Println("Erreur : argument manquant")
    			return BaseInst
			}
			Type = INSTRUCTION_METTRE

			argumentA = GetAdress(parts[1])
			argumentB = GetValue(parts[2])
		case "AFFICHER":
			if len(parts) < 2 { // verifie le nombre d'argument
    			fmt.Println("Erreur : argument manquant")
    			return BaseInst
			}
			Type = INSTRUCTION_AFFICHER

			argumentA = GetAdress(parts[1]) // pour la sytaxe AFFICHER address
		case "IMPRIMER":
			if len(parts) < 2 { // verifie le nombre d'argument
    			fmt.Println("Erreur : argument manquant")
    			return BaseInst
			}
			Type = INSTRUCTION_IMPRIMER

			argumentA = GetAdress(parts[1]) // pour la sytaxe AFFICHER address
		case "AJOUTER":
			Type = INSTRUCTION_AJOUTER
			argumentA , argumentB , argumentC , err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "SOUSTRAIRE":
			Type = INSTRUCTION_SOUSTRAIRE
			argumentA , argumentB , argumentC ,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "MULTIPLIER":
			Type = INSTRUCTION_MULTIPLIER
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "DIVISER_ENTIER":
			Type = INSTRUCTION_DIVISER_ENTIER
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "CONDITION_SUPERIEURE":
			Type = INSTRUCTION_CONDITION_SUPERIEURE
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "CONDITION_INFERIEURE":
			Type = INSTRUCTION_CONDITION_INFERIEURE
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "CONDITION_EGAL":
			Type = INSTRUCTION_CONDITION_EGAL
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "BOOLEEN_ET":
			Type = INSTRUCTION_BOOLEEN_ET
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "BOOLEEN_OU":
			Type = INSTRUCTION_BOOLEEN_OU
			argumentA , argumentB , argumentC ,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "BOOLEEN_NON":
			Type = INSTRUCTION_BOOLEEN_NON

			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}

			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "TAILLE_MEMOIRE":
			Type = INSTRUCTION_MEMSIZE

			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}

			argumentA = GetNumber(parts[1])
		case "EXECUTION":
			Type = INSTRUCTION_EXECUTION
		case "FONCTION":
			Type = INSTRUCTION_FONC

			if len(parts) < 2{
				fmt.Println("Erreur : arguments manquant")
				return BaseInst
			}

			argumentA = Argument{
				Type: ARGS_TYPE_NAME,
				Value: parts[1],
			}
		case "RETOUR":
			Type = INSTRUCTION_RETOUR
		case "EXECUTER":
			Type = INSTRUCTION_EXECUTER

			if len(parts) < 2{
				fmt.Println("Erreur : arguments manquant")
				return BaseInst
			}

			argumentA = Argument{
				Type: ARGS_TYPE_NAME,
				Value: parts[1],

			}

		case "SI":
			if len(parts) < 2{
				fmt.Println("Erreur : arguments manquant")
				return BaseInst
			}
			Type = INSTRUCTION_SI
		    argumentA = GetAdress(parts[1])


		case "SINON":
			if len(parts) < 2{
				fmt.Println("Erreur : arguments manquant")
				return BaseInst
			}
			Type = INSTRUCTION_SINON
		    argumentA = GetAdress(parts[1])

		case "FIN":
			Type = INSTRUCTION_FIN
		case "REPETER":
			Type = INSTRUCTION_REPETER
		case "SAUT":
			Type = INSTRUCTION_SAUT
		case "COPIER":
			Type = INSTRUCTION_COPIER

			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}

			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "CONVERTIRE":
			if len(parts) < 3 { // verifie le nombre d'argument
    			fmt.Println("Erreur : argument manquant")
    			return BaseInst
			}
			Type = INSTRUCTION_CONVERTIRE
			argumentA = GetAdress(parts[1])

			argumentB = GetTypeType(parts[2])

		case "EMPILER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_EMPILER
			argumentA = GetAdress(parts[1])
		case "DEPILER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_DEPILER
			argumentA = GetAdress(parts[1])
		case "EMPILER_ARGUMENT":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_EMPILER_ARGUMENT
			argumentA = GetAdress(parts[1])
		case "DEPILER_ARGUMENT":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_DEPILER_ARGUMENT
			argumentA = GetAdress(parts[1])

		case "ALLOUER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_ALLOUER
			argumentA = GetAdress(parts[1])
		case "LIBERER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_LIBERER
			argumentA = GetAdress(parts[1])
		case "CARATERE":
			Type = INSTRUCTION_CARATERE
			argumentA , argumentB , argumentC,err = MATH_EXPRETION(parts) // just need three addresses
			if err != nil {return BaseInst}
		case "ENTRER":

			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_ENTRER
			argumentA = GetAdress(parts[1])
		case "METTRE_LISTE":
			if len(parts) < 4{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_METTRE_LISTE
			argumentA , argumentB , argumentC , err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "RECUPERER_LISTE":
			if len(parts) < 4{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_RECUPERER_LISTE
			argumentA , argumentB , argumentC ,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "GOFUNC":
			Type = INSTRUCTION_GOFUNC

			if len(parts) < 2{
				fmt.Println("Erreur : arguments manquant")
				return BaseInst
			}

			argumentA = Argument{
				Type: ARGS_TYPE_NAME,
				Value: parts[1],

			}
		case "LIRE":
			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_LIRE
			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "EFFACER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_EFFACER
			argumentA = GetAdress(parts[1])
		case "ECRIRE":
			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_ECRIRE
			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "FUSIONER":
			Type = INSTRUCTION_FUSIONER
			argumentA , argumentB , argumentC ,err = MATH_EXPRETION(parts)
			if err != nil {return BaseInst}
		case "LONGUEUR":
			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_LONGUEUR
			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "PORTION":
			if len(parts) < 5{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_PORTION
			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
			argumentC = GetAdress(parts[3])
			argumentD = GetAdress(parts[4])
		case "LIBERATION":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_LIBERATION
			argumentA = GetAdress(parts[1])
		case "OBTENIR_TYPE":
			if len(parts) < 3{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_OBTENIR_TYPE
			argumentA = GetAdress(parts[1])
			argumentB = GetAdress(parts[2])
		case "QUITTER":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_QUITTER
			argumentA = GetAdress(parts[1])
		case "AUTREMENT":
			if len(parts) < 1{
				fmt.Println("Erreur : argument manquant")
				return BaseInst
			}
			Type = INSTRUCTION_AUTREMENT
		case "LOCAL":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_LOCAL
			argumentA = GetAdress(parts[1])
		case "POUR":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_POUR
			argumentA = GetAdress(parts[1])
		case "CAS":
			if len(parts) < 2{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_CAS
			argumentA = GetAdress(parts[1])
		case "DEFAUT":
			if len(parts) < 1{
				fmt.Println("Erreur : argument manquant")
				return  BaseInst
			}
			Type = INSTRUCTION_DEFAUT
		}


	// base instruction
	return Instruction{
		Type: Type,
		Args: [4]Argument{
			argumentA,
			argumentB,
			argumentC,
			argumentD,
		},
	}

}

func Parse(text string) []Instruction{
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n") // decoupe le text en ligne

    var instructions []Instruction

    for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
    		continue
		}
		if strings.HasPrefix(line, "//"){continue}
        instruction := line_to_instruction(line)

		instruction.LineNumber = i + 1
    	instruction.SourceLine = line
        instructions = append(instructions, instruction)


    }
	instructions = append(instructions, Instruction{
		Type: EOF,
		Args: BaseArgs,
	})
	return  instructions

}
