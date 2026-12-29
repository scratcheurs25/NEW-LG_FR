package parser

import (
	"errors"
	"fmt"
	"lgfr/tokenizer"
	"slices"
	"strings"
)

type NODE struct {
	TOKEN tokenizer.TOKEN
	Child_Node []NODE
}
// ptr = &x , send ptr of x
// and we can get the value stored a prt using *ptr
// by editing *ptr we edit x as well
func Pop[T any](s *[]T) (T, error) {
    if len(*s) > 0 {
        topElement := (*s)[len(*s)-1]
        *s = (*s)[:len(*s)-1]
        return topElement, nil
    }
    fmt.Println("Stack is Empty")
    return *new(T), errors.New("empty stack")
}



//make an expresion node
func make_Expr_node(expr []tokenizer.TOKEN)(NODE,error, bool){

	var supported_key_word []int = []int{
		tokenizer.TOKEN_LEFT_PARENTISESE,
		tokenizer.TOKEN_RIGHT_PARENTISESE,
		tokenizer.TOKEN_PLUS,
		tokenizer.TOKEN_MOIN,
		tokenizer.TOKEN_FOIS,
		tokenizer.TOKEN_DIVISER,
		tokenizer.TOKEN_NOMBRE,
		tokenizer.TOKEN_STRING,
		tokenizer.TOKEN_IDENTIFIANT,
		tokenizer.TOKEN_COMME,
		tokenizer.TOKEN_type,
		tokenizer.TOKEN_ENTRER,
	}

	var PARENTISES_STACK []int
	var NodeChild []NODE
	var OPERATOR []int
	var num_of_negatif = 0
	var last_token = 0
	// search for symbol 1)
	isSymbol := true
	for index,token := range expr{
		if !(slices.Contains(supported_key_word, token.Type)){
			return NODE{}, errors.New("token imposible dans une exprsion"), false
		}

		if token.Type == tokenizer.TOKEN_LEFT_PARENTISESE{
			if len(PARENTISES_STACK) == 0 && !isSymbol {
        			return NODE{}, errors.New("opérateur manquant avant ("), false
    		}

			PARENTISES_STACK = append(PARENTISES_STACK, index+1)
		}
		if token.Type == tokenizer.TOKEN_RIGHT_PARENTISESE{
			value , err := Pop(&PARENTISES_STACK)
			if err != nil{return NODE{} , errors.New("une paratese et refermer sans être ouverte"), false}
			if len(PARENTISES_STACK) != 0{continue}
			node , err , a := make_Expr_node(expr[value:index])
			isSymbol = a
			if err != nil{return NODE{} , err , false}
			NodeChild = append(NodeChild, node)
		}
		if len(PARENTISES_STACK) != 0{continue}
		if token.Type == tokenizer.TOKEN_NOMBRE{
			if !isSymbol{
				return NODE{} , errors.New("un nombre ne peut pas suivre une autre valeur non operateur") , false
			}
			isSymbol = false
			node := NODE{
				TOKEN: token,
				Child_Node: nil,
			}
			NodeChild = append(NodeChild, node)
		}

		if token.Type == tokenizer.TOKEN_STRING{
			if !isSymbol{
				return NODE{} , errors.New("un string ne peut pas suivre une autre valeur non operateur") , false
			}
			isSymbol = false
			node := NODE{
				TOKEN: token,
				Child_Node: nil,
			}
			NodeChild = append(NodeChild, node)
		}
		if token.Type == tokenizer.TOKEN_IDENTIFIANT{
			if !isSymbol{
				return NODE{} , errors.New("un identifiant ne peut pas suivre une autre valeur non operateur") , false
			}
			isSymbol = false
			node := NODE{
				TOKEN: token,
				Child_Node: nil,
			}
			NodeChild = append(NodeChild, node)
		}
		if token.Type == tokenizer.TOKEN_ENTRER{
			if !isSymbol{
				return NODE{} , errors.New("une entrer ne peut pas suivre une autre valeur non operateur") , false
			}
			isSymbol = false
			node := NODE{
				TOKEN: token,
				Child_Node: nil,
			}
			NodeChild = append(NodeChild, node)
		}
		if token.Type == tokenizer.TOKEN_type{
			if last_token != tokenizer.TOKEN_COMME{return NODE{}, errors.New("un token type dois être preceder d'un token COMME dans une expresion"), false}
			if !isSymbol{
				return NODE{} , errors.New("un type ne peut pas suivre un autre string ou nombre ou identifiant ou type") , false
			}
			isSymbol = false
			node := NODE{
				TOKEN: token,
				Child_Node: nil,
			}
			NodeChild = append(NodeChild, node)
		}
		if token.Type == tokenizer.TOKEN_COMME{
			if isSymbol{return NODE{}, errors.New("un symbol dois être suivis par un nombre: +"), false}
			isSymbol = true
			OPERATOR = append(OPERATOR, 6) // comme

		}
		if token.Type == tokenizer.TOKEN_PLUS{
			if isSymbol{return NODE{}, errors.New("un symbol dois être suivis par un nombre: +"), false}
			isSymbol = true
			OPERATOR = append(OPERATOR, 1) // plus
		}
		if token.Type == tokenizer.TOKEN_MOIN{
			if isSymbol{
				num_of_negatif += 1
				OPERATOR = append(OPERATOR, 5)// negatif
			}else{
				isSymbol = true
				OPERATOR = append(OPERATOR, 2) // moin
			}
		}
		if token.Type == tokenizer.TOKEN_FOIS{
			if isSymbol{return NODE{}, errors.New("un symbol dois être suivis par un nombre: *"), false}
			isSymbol = true
			OPERATOR = append(OPERATOR, 3) // fois
		}
		if token.Type == tokenizer.TOKEN_DIVISER{
			if isSymbol{return NODE{}, errors.New("un symbol dois être suivis par un nombre: /"), false}
			isSymbol = true
			OPERATOR = append(OPERATOR, 4) // diviser
		}
		last_token = token.Type
	}
	if len(PARENTISES_STACK) != 0 {return NODE{} , errors.New("parentese non refermer"), false}
	//2) order of operation
	//scan for negatif value
	var order_of_operation []int
	for index, operation := range OPERATOR{
		if operation == 5{ //negate
			order_of_operation = append(order_of_operation, index)
		}
	}
	// scan for comme
	for index, operation := range OPERATOR{
		if operation == 6{ //comme
			order_of_operation = append(order_of_operation, index)
		}
	}
	// scan for / and *
	for index, operation := range OPERATOR{
		if operation == 4{ //diviser
			order_of_operation = append(order_of_operation, index)
		}
		if operation == 3{ // fois
			order_of_operation = append(order_of_operation, index)
		}
	}
	//scan for + and -
	for index, operation := range OPERATOR{
		if operation == 1{ //plus
			order_of_operation = append(order_of_operation, index)
		}
		if operation == 2{ // moin
			order_of_operation = append(order_of_operation, index)
		}
	}
	//3) generate node
	//the plus num of negatif is beacause negatif get one args but we want two
	if len(NodeChild)+num_of_negatif != len(OPERATOR)+1 { return NODE{}, errors.New("nombre d'opérandes invalide") , false}
	for _,index := range order_of_operation{
		TOKEN := 0
		switch OPERATOR[index]{
			case 1: TOKEN = tokenizer.TOKEN_PLUS
			case 2: TOKEN = tokenizer.TOKEN_MOIN
			case 3: TOKEN = tokenizer.TOKEN_FOIS
			case 4: TOKEN = tokenizer.TOKEN_DIVISER
			case 5: TOKEN = tokenizer.TOKEN_MOIN
			case 6: TOKEN = tokenizer.TOKEN_COMME
		}
		if OPERATOR[index] != 5{
			node := NODE{
				TOKEN: tokenizer.TOKEN{Type: TOKEN,Value: nil},
				Child_Node: []NODE{
    				NodeChild[index],
    				NodeChild[index+1],
				},
			}
			NodeChild = append(
        		NodeChild[:index],
        		append([]NODE{node}, NodeChild[index+2:]...)...,
    		)//merge les deux node
			OPERATOR = append(
				OPERATOR[:index],
				append([]int{},  OPERATOR[index+1:]...)...,
			)
			for x := range order_of_operation{ //retirer les valeur
				if order_of_operation[x] > index{ order_of_operation[x] -= 1 }
			}
		}else{//if it's a minus
			node := NODE{
				TOKEN: tokenizer.TOKEN{Type: TOKEN,Value: nil},
				Child_Node: []NODE{
    				NodeChild[index],
				},
			}
			NodeChild[index] = node

		}

	}
	if len(NodeChild) != 1{ return NODE{} , errors.New("expresion invalide"), false}

	return NodeChild[0] , nil, isSymbol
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

func AFFICHER(tokens []tokenizer.TOKEN) NODE{

	expression , err , _ := make_Expr_node(tokens[1:len(tokens)-1])

	if err != nil{
		panic(err)
	}
	node := NODE{
		TOKEN : tokens[0],
		Child_Node : []NODE{
			expression,
		},
	}
	return node
}

func IMPRIMER(tokens []tokenizer.TOKEN) NODE{

	expression , err , _ := make_Expr_node(tokens[1:len(tokens)-1])

	if err != nil{
		panic(err)
	}
	node := NODE{
		TOKEN : tokens[0],
		Child_Node : []NODE{
			expression,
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

	expression , err , _ := make_Expr_node(tokens[3:len(tokens)-1])

	if err != nil{
		panic(err)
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

//node is a block node
func ParseINSTUCTION(tokens []tokenizer.TOKEN) (NODE){
	fmt.Println("line")
	tokenizer.DebugTokens(tokens)

	Instruction_Type := tokens[0]

	switch Instruction_Type.Type{
		case tokenizer.TOKEN_VARIABLE:
			return VARIABLE(tokens)
		case tokenizer.TOKEN_METTRE:
			return METTRE(tokens)
		case tokenizer.TOKEN_AFFICHER:
			return AFFICHER(tokens)
		case tokenizer.TOKEN_IMPRIMER:
			return IMPRIMER(tokens)
		}
	return NODE{}

}

type loacation struct{
	index int
	TOKEN tokenizer.TOKEN
}

func ParseBlock(tokens [][]tokenizer.TOKEN,BaseToken tokenizer.TOKEN) (NODE,error){
	block := NODE{ // progarm
		TOKEN: BaseToken,
		Child_Node: make([]NODE, 0),
	}
	var STACK []loacation
	for x,i := range tokens{
		if len(i) == 0  {continue}
		if i[0].Type == tokenizer.TOKEN_REPETER{
			STACK = append(STACK, loacation{index: x , TOKEN: i[0]})
		}
		if i[0].Type == tokenizer.TOKEN_FIN{
			if (len(STACK) == 0){return NODE{} , errors.New("FIN qui ne ferme pas de block")}
			valeur , err := Pop(&STACK)
			if len(STACK) != 0 {continue}
			if (err != nil){return NODE{} , err}
			node , err := ParseBlock(tokens[valeur.index+1:x],valeur.TOKEN)
			if (err != nil){return NODE{} , err}
			block.Child_Node = append(block.Child_Node, node)
			continue
		}
		if (len(STACK) != 0){continue}
		block.Child_Node = append(block.Child_Node, ParseINSTUCTION(i))
	}
	if len(STACK) != 0 {
    	return NODE{}, errors.New("REPETER sans FIN")
	}
	return block , nil
}
func Parse(tokens []tokenizer.TOKEN) (NODE , error){
	var lines [][]tokenizer.TOKEN = make([][]tokenizer.TOKEN, len(tokens))
	current_line := 0
	for _,i := range tokens{ // get all the line of token
		lines[current_line] = append(lines[current_line], i)
		if i.Type == tokenizer.TOKEN_POINT{
			current_line += 1
		}
	}
	node , err := ParseBlock(lines,tokenizer.TOKEN{})
	if (err != nil){return NODE{} , err}
	return node , nil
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
	tokenizer.TOKEN_PLUS: "ADDITION",
	tokenizer.TOKEN_MOIN: "SOUSTRACTION",
	tokenizer.TOKEN_FOIS: "MULTIPLICATION",
	tokenizer.TOKEN_DIVISER : "DIVISION",
	tokenizer.TOKEN_LEFT_PARENTISESE : "(",
	tokenizer.TOKEN_RIGHT_PARENTISESE : ")",
	tokenizer.TOKEN_AFFICHER : "AFFICHER",
	tokenizer.TOKEN_STRING : "TEXT",
	tokenizer.TOKEN_COMME : "COMME",
	tokenizer.TOKEN_IMPRIMER : "IMPRIMER",
	tokenizer.TOKEN_ENTRER : "ENTRER",
	tokenizer.TOKEN_REPETER : "REPETER",
	tokenizer.TOKEN_FIN : "FIN",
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
