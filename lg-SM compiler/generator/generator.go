package generator

import (
	"fmt"
	"lgsm/parser"
	"strconv"
)

// transform parser.Instruction to go


func Mettre_second(argument parser.Argument)string{

	Type := argument.Type

	switch Type{

		case parser.ARGS_TYPE_VALEUR_ENTIER:
			num , ok := argument.Value.(int)
			if !ok{
				return "fY int"

			}
			return "RT_Int_to_byte(int64("+strconv.Itoa(num)+"))"
		case parser.ARGS_TYPE_VALEUR_TEXT:
			str , ok := argument.Value.(string)
			if !ok{
				return "fY str"
			}

			return "RT_String_to_byte("+strconv.Quote(str)+")"
		case parser.ARGS_TYPE_VALEUR_CARATERE:
			byt , ok := argument.Value.(byte)
			if !ok{
				return "no"
			}
			return "[]byte{" + strconv.Itoa(int(byt)) + "}"
		case parser.ARGS_TYPE_BOOLEEN:
			bol , ok := argument.Value.(bool)
			if !ok{
				return "fY bool"
			}
			return "RT_Bool_to_byte("+strconv.FormatBool(bol)+")"

	}



	return "RT_Int_to_byte(255)"

}

func ADDRESS(argument parser.Argument)string{
			switch argument.Type{
				case parser.ARGS_TYPE_CONST:
					name , ok := argument.Value.(string)
					if !ok{
						return "//aucun str stoker\n"
					}
					return "RT_GET_CONST(" + strconv.Quote(name) + ")"
				case parser.ARGS_TYPE_ADDRESS:
					Address , ok := argument.Value.(int)
					if !ok{
						return "//aucun int stoker\n"
					}
					return strconv.Itoa(Address)


			}
		return "0"
}

func Transform(instrution parser.Instruction) string{


	switch instrution.Type{

	case parser.INSTRUCTION_CONST:
		name , ok := instrution.Args[0].Value.(string)
		if (!ok){
			return "// erreur : nom de constante invalide\n"
		}
		ArgB := instrution.Args[1]

		if ArgB.Type == parser.ARGS_TYPE_PRO_ADDRESS_LIBRE{

			return ("RT_Const_maker(" + strconv.Quote(name) + ", RT_PRO_ADDRESSE_LIBRE())\n")

		}else {
			argb , okTwo := ArgB.Value.(int)
			if !okTwo{
				return "//aucun int stoker\n"
		}
			return ("RT_Const_maker(" + strconv.Quote(name) + ", "+ strconv.Itoa(argb) +")\n")
		}

		case parser.INSTRUCTION_EXECUTION:
			return ("func main(){\n")
		case parser.EOF:
			return ("}")
		case parser.INSTRUCTION_MEMSIZE:

			arg:= instrution.Args[0]
			if arg.Type == parser.ARGS_TYPE_VALEUR_ENTIER{
				argA , ok := arg.Value.(int)
				if !ok{
					return "//aucun int stoker\n"
				}

				return ("RT_Make_Mem(" + strconv.Itoa(argA) +")\n")

			}else{
				return "//TAILLE MEMOIRE DOIS AVOIRE UNE VALEUR ENTIERE\n"
			}
		case parser.INSTRUCTION_TYPE:


			argsFirst := instrution.Args[0]
			Type , ok := instrution.Args[1].Value.(int8)
			if !ok{
					return "//aucun int stoker\n"
			}
			return "RT_Set_type(" + ADDRESS(argsFirst) + "," + strconv.Itoa(int(Type)) + ")\n"


		case parser.INSTRUCTION_METTRE:
			argsFirst := instrution.Args[0]
			argsSecond := instrution.Args[1]
			return "RT_Set_value(" + ADDRESS(argsFirst) + "," + Mettre_second(argsSecond) + ")\n"
		case parser.INSTRUCTION_AFFICHER:
			argsFirst := instrution.Args[0]
			return "RT_Afficher(" + ADDRESS(argsFirst) + ")\n"
		case parser.INSTRUCTION_IMPRIMER:
			argsFirst := instrution.Args[0]
			return "RT_IMPRIMER(" + ADDRESS(argsFirst) + ")\n"

		case parser.INSTRUCTION_FONC:

			name , ok := instrution.Args[0].Value.(string)

			if !ok{
				fmt.Println("invalide Fonction Name")
			}

			return "func CSM_"+ name + "()int{\n"
		case parser.INSTRUCTION_RETOUR:
			return "return 1\n}\n"
		case parser.INSTRUCTION_EXECUTER:
			name , ok := instrution.Args[0].Value.(string)

			if !ok{
				fmt.Println("invalide Fonction Name")
			}

			return "CSM_"+ name + "()\n"
		case parser.INSTRUCTION_SI:
			argsFirst := instrution.Args[0]
			return "if RT_test_SI(" + ADDRESS(argsFirst) + "){\n"

		case parser.INSTRUCTION_SINON:
			argsFirst := instrution.Args[0]
			return "if RT_test_SINON(" + ADDRESS(argsFirst) + "){\n"

		case parser.INSTRUCTION_FIN:
			text := ""
			argumentA := instrution.Args[0]

			num , ok := argumentA.Value.(int)

			if !ok{
				return "//ereur of some kind"
			}

			for i := 0 ; i != num ; i++{
				text = text + "}\n"
			}

			return text
		case parser.INSTRUCTION_REPETER:
			return "for (true){\n"
		case parser.INSTRUCTION_SAUT:
			return "break;\n"
		case parser.INSTRUCTION_FIN_REPETER:
			return "}\n"
		case parser.INSTRUCTION_COPIER:
			argsFirst := instrution.Args[0]
			argsSecond := instrution.Args[1]

			return  "RT_copy("+ADDRESS(argsFirst)+","+ADDRESS(argsSecond)+")\n"
		case parser.INSTRUCTION_CONVERTIRE:
				argsFirst := instrution.Args[0]
				Type , ok := instrution.Args[1].Value.(int8)
				if !ok{
					return "//aucun int8 stoker\n"
				}
				return "RT_Convert(" + ADDRESS(argsFirst) + "," + strconv.Itoa(int(Type)) + ")\n"
		case parser.INSTRUCTION_AJOUTER:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_AJOUTER("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_SOUSTRAIRE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_SOUSTRAIRE("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_MULTIPLIER:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_MULTIPLIER("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_DIVISER_ENTIER:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_DIVISER_ENTIER("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"



		case parser.INSTRUCTION_CONDITION_EGAL:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_CONDITION_EGAL("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_CONDITION_INFERIEURE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_CONDITION_INFERIEURE("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_CONDITION_SUPERIEURE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_CONDITION_SUPERIEURE("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_BOOLEEN_ET:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_BOOLEEN_ET("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_BOOLEEN_OU:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_BOOLEEN_OU("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_BOOLEEN_NON:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			return "RT_BOOLEEN_NON("+ADDRESS(argsA)+","+ADDRESS(argsB)+")\n"
		case parser.INSTRUCTION_EMPILER:
			arg := instrution.Args[0]
			return "RT_EMPILER("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_DEPILER:
			arg := instrution.Args[0]
			return "RT_DEPILER("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_EMPILER_ARGUMENT:
			arg := instrution.Args[0]
			return "RT_EMPILER_ARGUMENT("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_DEPILER_ARGUMENT:
			arg := instrution.Args[0]
			return "RT_DEPILER_ARGUMENT("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_ALLOUER:
			arg := instrution.Args[0]
			return "RT_ALLOUER("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_LIBERER:
			arg := instrution.Args[0]
			return "RT_LIBERER("+ADDRESS(arg)+")\n"
		case parser.INSTRUCTION_CARATERE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_CHARATER("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_ENTRER:
			argsA := instrution.Args[0]

			return "RT_ENTRER(" + ADDRESS(argsA) + ")\n"
		case parser.INSTRUCTION_METTRE_LISTE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_Set_List_Element("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_RECUPERER_LISTE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_Get_List_Element("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_GOFUNC:
			name , ok := instrution.Args[0].Value.(string)

			if !ok{
				fmt.Println("invalide Fonction Name")
			}

			return name + "()\n"
		case parser.INSTRUCTION_EFFACER:
			argsA := instrution.Args[0]

			return "RT_EFFACER("+ADDRESS(argsA)+")\n"
		case parser.INSTRUCTION_LIRE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			return "RT_LIRE_FICHIER("+ADDRESS(argsA)+","+ADDRESS(argsB)+")\n"
		case parser.INSTRUCTION_ECRIRE:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			return "RT_ECRIRE_FICHIER("+ADDRESS(argsA)+","+ADDRESS(argsB)+")\n"
		case parser.INSTRUCTION_FUSIONER:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]

			return "RT_FUSION_TEXT("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+")\n"
		case parser.INSTRUCTION_LONGUEUR:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			return "RT_LONGEUR("+ADDRESS(argsA)+","+ADDRESS(argsB)+")\n"
		case parser.INSTRUCTION_PORTION:
			argsA := instrution.Args[0]
			argsB := instrution.Args[1]
			argsC := instrution.Args[2]
			argsD := instrution.Args[3]
			return "RT_PORTION_TEXT("+ADDRESS(argsA)+","+ADDRESS(argsB)+","+ADDRESS(argsC)+","+ADDRESS(argsD)+")\n"
		case parser.INSTRUCTION_LIBERATION:
			argsA := instrution.Args[0]

			return "RT_LIBERATION("+ADDRESS(argsA)+")\n"
		}


	return "//non valid line\n"
}
