package generator

import (
	"fmt"
	"lgfr/parser"
	"lgfr/tokenizer"
	"strconv"
	"strings"
)

type Usage struct{
	usage  string
	Type int
}

var typeLabels = map[int]string{
	tokenizer.TYPE_NULL:     "NULL",
	tokenizer.TYPE_ENTIER:   "ENTIER",
	tokenizer.TYPE_CHARATER: "CARATERE",
	tokenizer.TYPE_BOOLEEN:  "BOOLEEN",
	tokenizer.TYPE_TEXT:     "TEXT",
	tokenizer.TYPE_LIST:     "LISTE",
}
var current_expresion_number int = 0

var variable_type = make(map[string]int)
//expresion to code (expresion) (MORE_CODE,usage,after)
func exprToCode(expr parser.NODE)(string,Usage,string){
	CODE := ""
	AFTER := ""

	if expr.TOKEN.Type == tokenizer.TOKEN_PLUS{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("une addition dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"

		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		if usageA.Type != usageB.Type {panic(" usageA :"+strconv.Itoa(usageA.Type)+"usageB:"+strconv.Itoa(usageB.Type))}
		CODE = CODE + "TYPE "+expresionName+" "+typeLabels[usageA.Type]+"\n"
		if usageA.Type == tokenizer.TYPE_ENTIER {CODE = CODE + "AJOUTER "+usageA.usage+" "+usageB.usage+" "+expresionName+"\n"}
		if usageA.Type == tokenizer.TYPE_TEXT {CODE = CODE + "FUSIONER "+usageA.usage+" "+usageB.usage+" "+expresionName+"\n"}
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , Usage{
						usage: expresionName,
						Type: usageA.Type,
						} , AFTER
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
				CODE = CODE + "SOUSTRAIRE #0 "+usageA.usage+" "+expresionName+"\n"
				AFTER = AFTER + "LIBERATION "+expresionName+"\n"
				if usageA.Type != tokenizer.TYPE_ENTIER {panic("better error handleling later")}
				return CODE , Usage{
						usage: expresionName,
						Type: tokenizer.TYPE_ENTIER,
						} , AFTER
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
			CODE = CODE + "SOUSTRAIRE "+usageA.usage+" "+usageB.usage+" "+expresionName+"\n"
			AFTER = AFTER + "LIBERATION "+expresionName+"\n"
			if usageA.Type != tokenizer.TYPE_ENTIER || usageA.Type != usageB.Type {panic("better error handleling later")}

			return CODE , Usage{
						usage: expresionName,
						Type: tokenizer.TYPE_ENTIER,
						}, AFTER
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
		CODE = CODE + "MULTIPLIER "+usageA.usage+" "+usageB.usage+" "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		if usageA.Type != tokenizer.TYPE_ENTIER || usageA.Type != usageB.Type {panic("better error handleling later")}
		return CODE , Usage{
						usage: expresionName,
						Type: tokenizer.TYPE_ENTIER,
						} , AFTER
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
		CODE = CODE + "DIVISER_ENTIER "+usageA.usage+" "+usageB.usage+" "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		if usageA.Type != tokenizer.TYPE_ENTIER || usageA.Type != usageB.Type {panic("better error handleling later")}
		return CODE , Usage{
						usage: expresionName,
						Type: tokenizer.TYPE_ENTIER,
						} , AFTER
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_COMME{
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		if len(expr.Child_Node) != 2{
			panic("un COMME dois avoir deux enfant dans l'AST")
		}
		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		code , usageA , after := exprToCode(expr.Child_Node[0])
		CODE += "TYPE " + expresionName + " " + typeLabels[usageA.Type] + "\n"
		CODE = CODE + code
		AFTER = AFTER + after
		code , usageB , after := exprToCode(expr.Child_Node[1])
		CODE = CODE + code
		AFTER = AFTER + after
		CODE = CODE + "COPIER "+usageA.usage+" "+expresionName+" \n"
		CODE = CODE + "CONVERTIRE "+expresionName+" "+usageB.usage+" \n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"
		return CODE , Usage{
						usage: expresionName,
						Type: usageB.Type,
						} , AFTER
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_NOMBRE{
		value , ok := expr.TOKEN.Value.(int)
		if !ok{
			panic("valeur de TOKEN NOMBRE non-entiere")
		}
		return "" , Usage{
						usage: "#"+strconv.Itoa(value),
						Type: tokenizer.TYPE_ENTIER,
						},""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_STRING{
		value , ok := expr.TOKEN.Value.(string)

		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}

		value = strings.ReplaceAll(value, "\n", `\n`)
		return "" , Usage{
				usage :"#<"+value+">" ,
				Type: tokenizer.TYPE_TEXT,
			}, ""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_IDENTIFIANT{
		value , ok := expr.TOKEN.Value.(string)
		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}
		fmt.Printf("type of a %s for var %s\n ",strconv.Itoa(variable_type[value]),value)
		return "" , Usage{
			usage :"@"+value ,
		 	Type: variable_type[value],}, ""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_type{
		value , ok := expr.TOKEN.Value.(int)
		if !ok{
			panic("valeur de TOKEN STRING pas text")
		}
		return "" , Usage{
				usage :typeLabels[value] ,
		 	Type: value,}, ""
	}
	if expr.TOKEN.Type == tokenizer.TOKEN_ENTRER {
		expresionName := "@"+ strconv.Itoa(current_expresion_number)
		current_expresion_number++

		CODE = expresionName + " PRO_ADDRESSE_LIBRE\n" + "ALLOUER "+expresionName+"\n"
		CODE = CODE + "TYPE "+expresionName+" TEXT\n"
		CODE = CODE + "ENTRER "+expresionName+"\n"
		AFTER = AFTER + "LIBERATION "+expresionName+"\n"


		return CODE , Usage{
				usage :expresionName ,
		 	Type: tokenizer.TYPE_TEXT,}, AFTER
	}

	return "",Usage{},""
}

//transform ast to LG-SM
// code , allocation
func makeNodeInstruction(node parser.NODE,isBlock bool)(string,string){
	ALLOCATION := ""
	CODE := ""
	switch node.TOKEN.Type{
		case tokenizer.TOKEN_VARIABLE:
			name , ok := node.Child_Node[0].TOKEN.Value.(string)
			if !ok{
				panic("nom de la variable imposible")
			}

			_ , ok = variable_type[name]
			if !ok{
				if !isBlock{
					CODE += "@"+name+" PRO_ADDRESSE_LIBRE\n"
					CODE += "ALLOUER @"+ name+"\n"
				}else{
					ALLOCATION += "@"+name+" PRO_ADDRESSE_LIBRE\n"
					ALLOCATION += "ALLOUER @"+ name+"\n"
				}
			}
				//           VAR                ID            TYPE          type
			Type , ok := node.Child_Node[0].Child_Node[0].Child_Node[0].TOKEN.Value.(int)
			if !ok{
				panic("invalid type")
			}

			TYPE := typeLabels[Type]
			CODE = CODE + "TYPE @"+name+" "+TYPE+"\n"
			fmt.Printf("%s %s %s\n", TYPE,strconv.Itoa(Type),name)
			variable_type[name] = Type
			return CODE , ALLOCATION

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

			CODE = CODE + "COPIER "+usage.usage+" @"+name+"\n" + after
			return CODE , ""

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
			CODE = CODE + "AFFICHER "+usage.usage+"\n"+ after
			return CODE , ""
		case tokenizer.TOKEN_IMPRIMER:
			CODE , usage , after := exprToCode(node.Child_Node[0])
			fmt.Println(CODE + after)
			CODE = CODE + "IMPRIMER "+usage.usage+"\n"+ after
			return CODE , ""
		case tokenizer.TOKEN_REPETER:
				CODE = "REPETER\n"
				for _,node := range node.Child_Node{
					code , allocation := makeNodeInstruction(node,true)
					ALLOCATION += allocation
					CODE = CODE + code
				}
				return ALLOCATION + CODE + "FIN\n" , ""
			}

	return "//unsuported instruction\n" , ""
}

func Transform(nodes []parser.NODE,TAILLE_MEMOIRE int)string{
	/*base code
	EXECUTION
	TAILLE_MEMOIRE tm
	*/
	HEADER := "EXECUTION\nTAILLE_MEMOIRE " +strconv.Itoa(TAILLE_MEMOIRE)+"\n"
	var CODE string;

	for _,node := range nodes{
		code , _ := makeNodeInstruction(node,false)
		CODE = CODE + code
	}
	fmt.Println(CODE)
	return HEADER + CODE
}
