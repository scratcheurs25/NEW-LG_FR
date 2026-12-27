package generator

import (
	"fmt"
	"lgfr/parser"
	"lgfr/tokenizer"
	"strconv"
)

var typeLabels = map[int]string{
	tokenizer.TYPE_NULL:     "NULL",
	tokenizer.TYPE_ENTIER:   "ENTIER",
	tokenizer.TYPE_CHARATER: "CARATERE",
	tokenizer.TYPE_BOOLEEN:  "BOOLEEN",
	tokenizer.TYPE_TEXT:     "TEXT",
	tokenizer.TYPE_LIST:     "LISTE",
}
var current_expresion_number int = 0

//expresion to code (expresion) (MORE_CODE,usage,after)
func exprToCode(expr parser.NODE)(string,string,string){
	CODE := ""
	AFTER := ""

	if expr.TOKEN.Type == tokenizer.TOKEN_PLUS{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("une addition dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		CODE = CODE + "AJOUTER "+usageA+" "+usageB+" "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , expresionName , AFTER
	}

	if expr.TOKEN.Type == tokenizer.TOKEN_MOIN{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			if len(expr.Child_Node) == 1{
				CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
				CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
				code , usageA , after := exprToCode(expr.Child_Node[0])
				CODE = CODE + code
				AFTER = AFTER + after
				CODE = CODE + "SOUSTRAIRE #0 "+usageA+" "+expresionName+"\n"
				AFTER = AFTER + "LIBERATION "+expresionName+"\n"
				return CODE , expresionName , AFTER
			}else{
				panic("une soustraction dois avoir deux ou un enfant dans l'AST")
			}
		}else{
			CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
			CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
			code , usageA , after := exprToCode(expr.Child_Node[0])
			CODE = CODE + code
			AFTER = AFTER + after
			code , usageB , after := exprToCode(expr.Child_Node[1])
			CODE = CODE + code
			AFTER = AFTER + after
			CODE = CODE + "SOUSTRAIRE "+usageA+" "+usageB+" "+expresionName+"\n"
			AFTER = AFTER + "LIBERATION "+expresionName+"\n"
			return CODE , expresionName , AFTER
		}
	}

	if expr.TOKEN.Type == tokenizer.TOKEN_FOIS{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("une multiplication dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		CODE = CODE + "MULTIPLIER "+usageA+" "+usageB+" "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , expresionName , AFTER
	}

	if expr.TOKEN.Type == tokenizer.TOKEN_DIVISER{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("une division dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		CODE = CODE + "DIVISER_ENTIER "+usageA+" "+usageB+" "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , expresionName , AFTER
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_COMME{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("un COMME dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		CODE = CODE + "TYPE "+expresionName+" ENTIER\n"
		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		CODE = CODE + "COPIER "+usageA+" "+expresionName+" \n"
		CODE = CODE + "CONVERTIRE "+expresionName+" "+usageB+" \n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , expresionName , AFTER
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_NOMBRE{
		value , ok := expr.TOKEN.Value.(int)
		if !ok{
			panic("valeur de TOKEN NOMBRE non-entiere")
		}
		return "" , "#"+strconv.Itoa(value),""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_STRING{
		value , ok := expr.TOKEN.Value.(string)
		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}
		return "" , "#<"+value+">" , ""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_IDENTIFIANT{
		value , ok := expr.TOKEN.Value.(string)
		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}
		return "" , "@"+value , ""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_type{
		value , ok := expr.TOKEN.Value.(int)
		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}
		return "" , typeLabels[value] , ""
	}

	return "","",""
}

//transform ast to LG-SM

func makeNodeInstruction(node parser.NODE)string{
	CODE := ""
	switch node.TOKEN.Type{
		case tokenizer.TOKEN_VARIABLE:
			name , ok := node.Child_Node[0].TOKEN.Value.(string)
			if !ok{
				panic("nom de la variable imposible")
			}
			CODE = "@"+name+" PRO_ADDRESSE_LIBRE\nALLOUER @"+ name+"\n"
			//           VAR                ID            TYPE          type
			Type , ok := node.Child_Node[0].Child_Node[0].Child_Node[0].TOKEN.Value.(int)
			if !ok{
				panic("invalid type")
			}
			TYPE := typeLabels[Type]
			CODE = CODE + "TYPE @"+name+" "+TYPE+"\n"

			return CODE

			/*
				VARIABLE
│   				└── IDENTIFIANT "test"
│       				└── TYPE
│           				└── ENTIER
			become
			@test PRO_ADDRESSE_LIBRE
			ALLOUER @test
			TYPE @test ENTIER
			*/
		case tokenizer.TOKEN_METTRE:
			name , ok := node.Child_Node[0].TOKEN.Value.(string)
			if !ok{
				panic("nom de la variable imposible")
			}
			CODE , usage , after := exprToCode(node.Child_Node[0].Child_Node[0].Child_Node[0])

			CODE = CODE + "COPIER "+usage+" @"+name+"\n" + after
			return CODE

			/*
				METTRE
    				└── IDENTIFIANT "test"
        				└── à
            				└── NOMBRE 25
			become
			COPIER #25 @test

			*/
		case tokenizer.TOKEN_AFFICHER:
			CODE , usage , after := exprToCode(node.Child_Node[0])
			fmt.Println(CODE + after)
			CODE = CODE + "AFFICHER "+usage+"\n"+ after
			return CODE
	}

	return "//unsuported instruction"
}

func Transform(nodes []parser.NODE,TAILLE_MEMOIRE int)string{
	/*base code
	EXECUTION
	TAILLE_MEMOIRE tm
	*/

	var CODE string = "EXECUTION\nTAILLE_MEMOIRE " +strconv.Itoa(TAILLE_MEMOIRE)+"\n"

	for _,node := range nodes{
		CODE = CODE + makeNodeInstruction(node)
	}
	fmt.Println(CODE)
	return CODE
}
