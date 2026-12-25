package parser

import (
	"errors"
	"fmt"
	"lgfr/tokenizer"
	"strings"
)

type NODE struct {
	TOKEN tokenizer.TOKEN
	Child_Node []NODE
}

//make an expresion node
//actually an expresion is only a number
func make_Expr_node(expr []tokenizer.TOKEN)(NODE,error){

	if expr[0].Type == tokenizer.TOKEN_NOMBRE{
		return NODE{
			TOKEN: expr[0],
			Child_Node: nil,
		} , nil
	}
	return NODE{} , errors.New("not an expresion")
}

func VARIABLE(tokens []tokenizer.TOKEN) NODE{
	if !(tokens[1].Type == tokenizer.TOKEN_IDENTIFIANT){
		panic("un indentifiant dois être apprès une declaration VARIABLE")
	}

	if !(tokens[2].Type == tokenizer.TOKEN_TYPE){
		panic("une VARIABLE dois avoir le Mot TYPE après le nom de celle si")
	}
	if !(tokens[3].Type == tokenizer.TOKEN_type){
		panic("une definition d'une variable de si finir par un type")
	}
	type_node := NODE{
		TOKEN :	tokens[3],
		Child_Node: nil,
	}
	TYPE_node := NODE{
		TOKEN: tokens[2],
		Child_Node: []NODE{
			type_node,
		},
	}
	identifiant_node := NODE{
		TOKEN: tokens[1],
		Child_Node: []NODE{
			TYPE_node,
		},
	}
	node := NODE{ // weird thing that make the AST
		TOKEN : tokens[0],
		Child_Node : []NODE{
			identifiant_node,
		},
	}
	return node
}

func METTRE(tokens []tokenizer.TOKEN) NODE{
	if !(tokens[1].Type == tokenizer.TOKEN_IDENTIFIANT){
		panic("un indentifiant dois être apprès un MOT-Clé METTre")
	}

	if !(tokens[2].Type == tokenizer.TOKEN_à){
		panic("un METTRE dois avoir le Mot à après le nom de la variable")
	}

	expression , err := make_Expr_node(tokens[3:len(tokens)-1])

	if err != nil{
		panic("expresion invalide")
	}
	à_node := NODE{
		TOKEN: tokens[2],
		Child_Node: []NODE{
			expression,
		},
	}
	identifiant_node := NODE{
		TOKEN: tokens[1],
		Child_Node: []NODE{
			à_node,
		},
	}
	node := NODE{
		TOKEN : tokens[0],
		Child_Node : []NODE{
			identifiant_node,
		},
	}
	return node
}


func ParseINSTUCTION(tokens []tokenizer.TOKEN) NODE{
	fmt.Println("line")
	tokenizer.DebugTokens(tokens)

	Instruction_Type := tokens[0]

	switch Instruction_Type.Type{
		case tokenizer.TOKEN_VARIABLE:
			return VARIABLE(tokens)
		case tokenizer.TOKEN_METTRE:
			return METTRE(tokens)

	}
	return NODE{}

}

func Parse(tokens []tokenizer.TOKEN) []NODE{
	var lines [][]tokenizer.TOKEN = make([][]tokenizer.TOKEN, len(tokens))
	current_line := 0
	for _,i := range tokens{ // get all the line of token
		lines[current_line] = append(lines[current_line], i)
		if i.Type == tokenizer.TOKEN_POINT{
			current_line += 1
		}
	}
	node := []NODE{}

	for _,i := range lines{ //
		if len(i) == 0{
			continue
		}
		node = append(node,ParseINSTUCTION(i))

	}
	return node
}


// DebugAST affiche directement le résultat de Parse, sans relancer l'analyse.
func DebugAST(nodes []NODE) {
	fmt.Print(FormatAST(nodes))
}

// FormatAST renvoie l'arbre sous forme de texte sans modifier les nœuds.
func FormatAST(nodes []NODE) string {
	var out strings.Builder
	out.WriteString("PROGRAMME\n")
	writeBranches(&out, nodes, "")
	return out.String()
}

func writeBranches(out *strings.Builder, nodes []NODE, prefix string) {
	for i, node := range nodes {
		branch, indent := "├── ", "│   "
		if i == len(nodes)-1 {
			branch, indent = "└── ", "    "
		}
		out.WriteString(prefix)
		out.WriteString(branch)
		out.WriteString(nodeLabel(node.TOKEN))
		out.WriteByte('\n')
		writeBranches(out, node.Child_Node, prefix+indent)
	}
}

var tokenLabels = map[int]string{
	tokenizer.TOKEN_NULL:        "NULL",
	tokenizer.TOKEN_VARIABLE:    "VARIABLE",
	tokenizer.TOKEN_IDENTIFIANT: "IDENTIFIANT",
	tokenizer.TOKEN_TYPE:        "TYPE",
	tokenizer.TOKEN_type:        "TYPE_VALEUR",
	tokenizer.TOKEN_METTRE:      "METTRE",
	tokenizer.TOKEN_à:           "à",
	tokenizer.TOKEN_NOMBRE:      "NOMBRE",
	tokenizer.TOKEN_POINT:       ".",
}

var typeLabels = map[int]string{
	tokenizer.TYPE_NULL:     "NULL",
	tokenizer.TYPE_ENTIER:   "ENTIER",
	tokenizer.TYPE_CHARATER: "CARATERE",
	tokenizer.TYPE_BOOLEEN:  "BOOLEEN",
	tokenizer.TYPE_TEXT:     "TEXT",
	tokenizer.TYPE_LIST:     "LISTE",
}

func nodeLabel(token tokenizer.TOKEN) string {
	if token.Type == tokenizer.TOKEN_type {
		if code, ok := token.Value.(int); ok {
			if name, known := typeLabels[code]; known {
				return name
			}
		}
	}
	label, known := tokenLabels[token.Type]
	if !known {
		label = fmt.Sprintf("TOKEN_INCONNU(%d)", token.Type)
	}
	if token.Value != nil {
		return fmt.Sprintf("%s %#v", label, token.Value)
	}
	return label
}
