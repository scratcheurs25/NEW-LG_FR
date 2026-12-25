package generator

import (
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
	if expr.TOKEN.Type == tokenizer.TOKEN_NOMBRE{ //only currently supported case
		value , ok := expr.TOKEN.Value.(int)
		if !ok{
			panic("valeur de TOKEN NOMBRE non-entiere")
		}
		return CODE , "#"+strconv.Itoa(value),""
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
	return CODE
}
