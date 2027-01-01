package tokenizer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type TOKEN struct{
	Type int
	Value any
}

const(
	TOKEN_NULL = 0
	TOKEN_VARIABLE = 1
	TOKEN_IDENTIFIANT = 2
	TOKEN_TYPE = 3 // le text TYPE
	TOKEN_type = 4 // le token ENTIER ou BOOLEEN par exemple
	TOKEN_METTRE = 5
	TOKEN_à = 6
	TOKEN_NOMBRE = 7
	TOKEN_POINT = 8
	TOKEN_PLUS = 9
	TOKEN_MOIN = 10
	TOKEN_FOIS = 11
	TOKEN_DIVISER = 12
	TOKEN_LEFT_PARENTISESE = 13
	TOKEN_RIGHT_PARENTISESE = 14
	TOKEN_STRING = 15
	TOKEN_AFFICHER = 16
	TOKEN_COMME = 17
	TOKEN_IMPRIMER = 18
	TOKEN_ENTRER = 19
	TOKEN_REPETER = 20
	TOKEN_FIN = 21

	TYPE_NULL int = 0
	TYPE_ENTIER int = 1
	TYPE_CHARATER int = 2
	TYPE_BOOLEEN int =3
	TYPE_TEXT int = 4
	TYPE_LIST int = 5

)


func SplitLine(line string) []string { // générer par IA mais commenter et ammeliorer par moi
    var parts []string // les parties
    var current strings.Builder // permet de faire un string modifiable par WriteRune ou autre
    insideBrackets := false // variable qui dit si on est entre <>
	insideGillmet := false // variable qui dit si on est entre ''
	is_number := false
	var is_normal bool = false
    for index, char := range line { // regarde tout les caratere d'une line et le store dans char


		if !insideBrackets && !insideGillmet {
        	if strings.HasPrefix(line[index:], "//") {
            	break
        	}
    	}



        switch char { // pour chaque char
        case '<': // si il y a un <
			is_normal = false
			is_number = false

			if !insideGillmet{
            	insideBrackets = true // on est entre <>
				if current.Len() > 0 {
					parts = append(parts, current.String())
					current.Reset()
				}// commencer un nouveaux token quand il y a un <
			}
			current.WriteRune(char) // ecrire le caratere
        case '>': // si il y a un >
			is_normal = false
			is_number = false
			if !insideGillmet{
            	insideBrackets = false // on est plus entre <>
			}
			current.WriteRune(char) // ecrire le caratere
		case '\'':
			is_normal = false
			is_number = false
			if !insideBrackets{
				insideGillmet = !insideGillmet
			}
			current.WriteRune(char)
		case '.', '+', '-', '*', '/', '(', ')':
			is_normal = false
    		if insideBrackets || insideGillmet {
        		current.WriteRune(char)
        		continue
    		}

    		is_number = false

    		if current.Len() > 0 {
        		parts = append(parts, current.String())
        		current.Reset()
    		}

    		parts = append(parts, string(char))
		case '0','1','2','3','4','5','6','7','8','9':
			if !insideBrackets{
				if is_normal == false && !is_number{
					if current.Len() > 0{
						parts = append(parts, current.String())
						current.Reset()
					}
					is_normal = false
					is_number = true
				}
			}
			current.WriteRune(char)

        case ' ', '\t': // si il y a un espace
			is_number = false
            if insideBrackets || insideGillmet{ // si on est dans des <>
                current.WriteRune(char) // alors ecrire le caratere
            } else if current.Len() > 0 { // sinon si curent n'est pas vide
                parts = append(parts, current.String())  // créer une part
                current.Reset() // reinitalise le string current
            }

        default: // si autre caratere
			is_normal = true
			is_number = false
            current.WriteRune(char) // juste ecrire
        }
    }
	// après la boucle
    if current.Len() > 0 { // si il y a un current actuelle
        parts = append(parts, current.String()) // l'écrire a part
    }

    return parts // evoyer part
}

func GetTypeInt(word string) (int,error) {
	switch word{
		case "ENTIER":
			return TYPE_ENTIER , nil
		case "BOOLEEN":
			return TYPE_BOOLEEN , nil
		case "TEXT":
			return TYPE_TEXT , nil
		case "CARATERE":
			return TYPE_CHARATER , nil
		case "LISTE":
			return TYPE_LIST , nil
		case "NULL":
			return TYPE_NULL , nil
		default:
			return TYPE_NULL , errors.New("type insuporter")
		}
	}
func custom_value(word string) TOKEN{ // for token like identitifier or type


	IntValue , err := strconv.Atoi(word)

	if err != nil{
		//not a int
		Type , err := GetTypeInt(word)

		if err != nil{

			if strings.HasPrefix(word, "<") && strings.HasSuffix(word, ">"){
				text := strings.TrimPrefix(strings.TrimSuffix(word,">"), "<") // remplace <hello world> par "hello world"

				// Remplace <hello world> par "hello world"
				// Les caractères \n sont interprétés comme des sauts de ligne.
				text = strings.ReplaceAll(text, `\n`, "\n")
				return TOKEN{
					Type: TOKEN_STRING,
					Value: text,
				}
			}

			return TOKEN{
				Type: TOKEN_IDENTIFIANT,
				Value: word,
			}
		}
		return TOKEN{
			Type: TOKEN_type,
			Value: Type,
		}

	}
	//case IntValue
	return TOKEN{
		Type : TOKEN_NOMBRE,
		Value: IntValue,
	}
}

func TOKENIZE(TEXT string) []TOKEN {
	TEXT = strings.ReplaceAll(TEXT, "\r\n", "\n")
	LINES := strings.Split(TEXT, "\n") // decoupe le text en ligne
	var TOKENS []TOKEN = make([]TOKEN, 0)
	for _, line := range LINES {
		line := SplitLine(line)
		for _,i := range line{

			switch i{
				case "VARIABLE":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_VARIABLE,
						Value: nil,
					})
				case "TYPE":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_TYPE,
						Value: nil,
					})
				case "METTRE":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_METTRE,
						Value: nil,
					})
				case "à":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_à,
						Value: nil,
					})
				case ".":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_POINT,
						Value: nil,
					})
				case "+":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_PLUS,
						Value: nil,
					})
				case "-":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_MOIN,
						Value: nil,
					})
				case "*":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_FOIS,
						Value: nil,
					})
				case "/":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_DIVISER,
						Value: nil,
					})
				case "(":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_LEFT_PARENTISESE,
						Value: nil,
					})
				case ")":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_RIGHT_PARENTISESE,
						Value: nil,
					})
				case "AFFICHER":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_AFFICHER,
						Value: nil,
					})
				case "COMME":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_COMME,
						Value: nil,
					})
				case "IMPRIMER":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_IMPRIMER,
						Value: nil,
					})
				case "ENTRER":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_ENTRER,
						Value: nil,
					})
				case "REPETER":
					TOKENS = append(TOKENS,
					TOKEN{
						Type : TOKEN_REPETER,
						Value : nil,
					})
				case "FIN":
					TOKENS = append(TOKENS,
					TOKEN{
						Type: TOKEN_FIN,
						Value: nil,
					})
				default :
					TOKENS = append(TOKENS, custom_value(i))
			}
		}
	}

	return TOKENS
}

// DebugTokens affiche le type et la valeur de chaque token sur une ligne.
func DebugTokens(tokens []TOKEN) {
	names := map[int]string{
		TOKEN_NULL:        "TOKEN_NULL",
		TOKEN_VARIABLE:    "TOKEN_VARIABLE",
		TOKEN_IDENTIFIANT: "TOKEN_IDENTIFIANT",
		TOKEN_TYPE:        "TOKEN_TYPE",
		TOKEN_type:        "TOKEN_type",
		TOKEN_METTRE:      "TOKEN_METTRE",
		TOKEN_à:           "TOKEN_à",
		TOKEN_NOMBRE:      "TOKEN_NOMBRE",
		TOKEN_POINT:       "TOKEN_POINT",
		TOKEN_PLUS: "TOKEN_PLUS",
		TOKEN_MOIN: "TOKEN_MOIN",
		TOKEN_FOIS: "TOKEN_FOIS",
		TOKEN_DIVISER : "TOKEN_DIVISER",
		TOKEN_LEFT_PARENTISESE : "TOKEN_LEFT_PARENTISESE",
		TOKEN_RIGHT_PARENTISESE : "TOKEN_RIGHT_PARENTISESE",
		TOKEN_AFFICHER : "TOKEN_AFFICHER",
		TOKEN_COMME : "TOKEN_COMME",
		TOKEN_STRING : "TOKEN_STRING",
		TOKEN_IMPRIMER : "TOKEN_IMPRIMER",
		TOKEN_ENTRER : "TOKEN_ENTRER",
		TOKEN_FIN : "TOKEN_FIN",
		TOKEN_REPETER : "TOKEN_REPERTER",
	}

	for _, token := range tokens {
		name, ok := names[token.Type]
		if !ok {
			name = "TOKEN_INCONNU"
		}
		fmt.Printf("Type: %s (%d) | Valeur: %#v\n", name, token.Type, token.Value)
	}
}
