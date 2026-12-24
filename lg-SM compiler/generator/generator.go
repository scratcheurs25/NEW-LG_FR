package generator

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// this is the lg-sm runtime
// lg-sm is compile to Golang
type RT_MemCase struct{
	StorageType int8
	Value []byte
}
type RT_Error struct{
	Type string
}

type RT_ARGUMENT struct{
	IsAddress bool
	Address int
	Immediate RT_MemCase
}

const(
		TYPE_NULL int8 = 0
		TYPE_ENTIER int8 = 1
		TYPE_CHARATER int8 = 2
		TYPE_BOOLEEN int8 = 3
		TYPE_TEXT int8 = 4
		TYPE_LIST int8 = 5
		
)
var (
	RT_MEMORY_TAPE []RT_MemCase
	RT_CONST_VAR = make(map[string]int) // @abc 3 give CONST_VAR["abc"] = 3
	RT_ARG_STACK []RT_MemCase
	RT_STACK []RT_MemCase
	RT_Allouer []bool
	RT_Reader = bufio.NewReader(os.Stdin) // pour lire la console
	RT_SCOPE []int
	RT_LAST_ELEMENT_IN_SCOPE int = 0
	RT_SCOPE_START []int
	BASE_CASE RT_MemCase = RT_MemCase{
			StorageType: 0,
			Value : []byte{},
		}
)
func RT_Make_Mem(size int){
	RT_Allouer = make([]bool, size)

	RT_LAST_ELEMENT_IN_SCOPE = 0
	RT_SCOPE_START = nil

	RT_SCOPE = make([]int, size+1) // car il commence a 1
	RT_MEMORY_TAPE = make([]RT_MemCase, size)
}
func RT_Const_maker(name string,value int){
    RT_CONST_VAR[name] = value
}

func RT_GET_CONST(name string) RT_ARGUMENT{
	return RT_MAKE_ADDRESS(RT_CONST_VAR[name])
	
}
func RT_Verify_Tape(address RT_ARGUMENT) {
    if !address.IsAddress {
        return
    }

    if address.Address < 0 ||
        address.Address >= len(RT_MEMORY_TAPE) {
        RT_MakeError("Adresse mémoire invalide")
    }
}

func RT_Set_type(address RT_ARGUMENT, Type int8){
	RT_Verify_Tape(address)

	if !address.IsAddress{
		RT_MakeError("impossible de changer le type d'une valeur immediate")
	}

	RT_MEMORY_TAPE[address.Address].StorageType = Type
}// for an instruction like TYPE ENTIER @testVar
func RT_GetType(address RT_ARGUMENT) int8{
	RT_Verify_Tape(address)
	if address.IsAddress{
		return  RT_MEMORY_TAPE[address.Address].StorageType
	}else{
		return address.Immediate.StorageType
	}
}
func RT_GET_CASE(address RT_ARGUMENT) RT_MemCase{
	RT_Verify_Tape(address)

	if !address.IsAddress{
		c := address.Immediate
        c.Value = append([]byte(nil), c.Value...)
        return c
	}

	return RT_MEMORY_TAPE[address.Address]
}
func RT_SET_CASE(address RT_ARGUMENT, mem RT_MemCase){
	RT_Verify_Tape(address)

	if !address.IsAddress{
		RT_MakeError("imposible de modifier la case memoire d'un immediat")
	}

	RT_MEMORY_TAPE[address.Address] = mem
}
func RT_Set_value(address RT_ARGUMENT, value []byte){
	RT_Verify_Tape(address)

	if !address.IsAddress{
		RT_MakeError("imposible de modifier la valeur d'une case memoire d'un immediat")
	}


	RT_MEMORY_TAPE[address.Address].Value = value
}
func RT_Get_value(address RT_ARGUMENT) []byte{
	RT_Verify_Tape(address)
	if address.IsAddress{
		return  RT_MEMORY_TAPE[address.Address].Value
	}else{
		return append([]byte(nil), address.Immediate.Value...)
	}
}
func RT_Convert(address RT_ARGUMENT, Type int8){
	RT_Verify_Tape(address)
	var value []byte
	switch RT_GetType(address) {
	case TYPE_NULL:
		RT_MakeError("le type NULL ne peux pas être utiliser dans un CONVERTIRE")
	case TYPE_ENTIER:
		value = RT_Convert_from_ENTIER(address,Type)
	case TYPE_BOOLEEN:
		value = RT_Convert_from_BOOLEEN(address,Type)
	case TYPE_TEXT:
		value = RT_Convert_from_TEXT(address,Type)
	case TYPE_CHARATER:
		value = RT_Convert_from_CARATERE(address,Type)
	}
	RT_Set_value(address,value)
}
func RT_Convert_from_CARATERE(address RT_ARGUMENT,Type int8) []byte {
	var final []byte
	switch Type{
		case TYPE_NULL:
			RT_MakeError("le type NULL ne peux pas être utiliser dans un CONVERTIRE")
		case TYPE_TEXT:
			final =	RT_String_to_byte(string(RT_Get_value(address)[0]))
			RT_Set_type(address,TYPE_TEXT)
	}
	return final
}
func RT_Convert_from_TEXT(address RT_ARGUMENT,Type int8) []byte {
	var final []byte
	switch Type{
		case TYPE_NULL:
			RT_MakeError("le type NULL ne peux pas être utiliser dans un CONVERTIRE")
		case TYPE_CHARATER:
			final = []byte{}
			final =	append(final, RT_Byte_to_string(RT_Get_value(address))[0])
			RT_Set_type(address,TYPE_CHARATER)
		case TYPE_ENTIER:
			final = []byte{}
			value := RT_Byte_to_string(RT_Get_value(address))
			num , err := strconv.Atoi(value)
			if err != nil{
				RT_MakeError("le text ne peux pas être convertie en entier")
			}
			final = RT_Int_to_byte(int64(num))
			RT_Set_type(address,TYPE_ENTIER)
	}
	return final
}
func RT_Convert_from_BOOLEEN(address RT_ARGUMENT,Type int8) []byte {
	var final []byte
	switch Type{
	case TYPE_NULL:
		RT_MakeError("le type NULL ne peux pas être utiliser dans un CONVERTIRE")
	case TYPE_ENTIER:
		a:= RT_Byte_to_bool(RT_Get_value(address))
		if a {
			final = RT_Int_to_byte(1)
		}else{
			final = RT_Int_to_byte(0)
		}
		RT_Set_type(address,TYPE_ENTIER)
	case TYPE_TEXT:
		a:= RT_Byte_to_bool(RT_Get_value(address))
		if a {
			final = RT_String_to_byte("vrais")
		}else{
			final = RT_String_to_byte("faux")
		}
		RT_Set_type(address,TYPE_TEXT)
	}
	return final
}
func RT_Convert_from_ENTIER(address RT_ARGUMENT,Type int8) []byte {
	var final []byte
	switch Type{
	case TYPE_NULL:
		RT_MakeError("le type NULL ne peux pas être utiliser dans un CONVERTIRE")
	case TYPE_ENTIER:
		final = RT_Get_value(address) // convert entier to entier
	case TYPE_TEXT://entier to text
		value := RT_Get_value(address)
		for 8 > len(value) - 1{
			value = append(value, byte(0))
		}

		intermedière := int64(binary.LittleEndian.Uint64(value))
		final = RT_String_to_byte(strconv.FormatInt(intermedière,10)) // this line covert int64 to string to byte
		RT_Set_type(address,TYPE_TEXT)
	case TYPE_BOOLEEN:
		final = RT_Bool_to_byte(RT_Byte_to_int(RT_Get_value(address)) != 0)
		RT_Set_type(address,TYPE_BOOLEEN)
	}
	return final
}

func RT_EFFACER(address RT_ARGUMENT){
	RT_Verify_Tape(address)

	RT_Set_value(address, []byte{})
}

func RT_LIRE_FICHIER(address RT_ARGUMENT, target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(target)

	if !(RT_GetType(address) == TYPE_TEXT && RT_GetType(target) == TYPE_TEXT){
		RT_MakeError("LIRE un fichier dois utiliser deux TYPE text")
	}
	file , err := os.ReadFile(RT_Byte_to_string(RT_Get_value(address)))
	if err != nil{
		RT_MakeError("imposible de lire un fichier inexistant")
	}
	RT_Set_value(target, file)
}

func RT_ECRIRE_FICHIER(address RT_ARGUMENT, target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(target)

	if !(RT_GetType(address) == TYPE_TEXT && RT_GetType(target) == TYPE_TEXT){
		RT_MakeError("ECRIRE un fichier dois utiliser deux TYPE text")
	}

	err := os.WriteFile(RT_Byte_to_string(RT_Get_value(address)), RT_Get_value(target), 0644)
	if err != nil{
		RT_MakeError("Erreur d'écritire dans un fichier : JSP")
	}

}
func RT_FUSION_TEXT(addressA RT_ARGUMENT, addressB RT_ARGUMENT , target RT_ARGUMENT){

	RT_Verify_Tape(addressA)
	RT_Verify_Tape(addressB)
	RT_Verify_Tape(target)

	if !(RT_GetType(addressA) == TYPE_TEXT && RT_GetType(addressB) == TYPE_TEXT && RT_GetType(target) == TYPE_TEXT){
		RT_MakeError("FUSIONER utilise trois addresse TYPE text")
	}
	text := RT_Byte_to_string(RT_Get_value(addressA)) + RT_Byte_to_string(RT_Get_value(addressB))
	RT_Set_value(target, RT_String_to_byte(text))
}

func RT_ENTRER(address RT_ARGUMENT){
	RT_Verify_Tape(address)
	if RT_GetType(address) != TYPE_TEXT{
		return
	}

	a , err := RT_Reader.ReadString('\n')//lis la console
	if err != nil && err != io.EOF{
		panic(err)
	}
	a = strings.TrimSuffix(a , "\n") // retire le saut de ligne
	a = strings.TrimSuffix(a , "\r") // retire le saut de ligne mais autre

	RT_Set_value(address,RT_String_to_byte(a))
}

func RT_CHARATER(Which RT_ARGUMENT , Where RT_ARGUMENT , Target RT_ARGUMENT){
	RT_Verify_Tape(Which)
	RT_Verify_Tape(Where)
	RT_Verify_Tape(Target)
	a:= RT_Byte_to_string(RT_Get_value(Where))[RT_Byte_to_int(RT_Get_value(Which))]
	RT_Set_type(Target,TYPE_CHARATER)
	RT_Set_value(Target, []byte{a})
}

func RT_LONGEUR(address RT_ARGUMENT,target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(target)

	if RT_GetType(address) != TYPE_TEXT{
		RT_MakeError("impossible de lire la longeure d'autre chose que de TEXT")
	}

	if RT_GetType(target) != TYPE_ENTIER{
		RT_MakeError("dans un longeur , la sible doir être un ENTIER")
	}

	RT_Set_value(target , RT_Int_to_byte(int64(len(RT_Get_value(address))))) // oui il y a 5 )

}

func RT_PORTION_TEXT(address RT_ARGUMENT, debut_index_address RT_ARGUMENT , fin_index_address RT_ARGUMENT , target RT_ARGUMENT){

	RT_Verify_Tape(address)
	RT_Verify_Tape(debut_index_address)
	RT_Verify_Tape(fin_index_address)
	RT_Verify_Tape(target)

	if RT_GetType(address) != TYPE_TEXT{
		RT_MakeError("impossible de recuperer la portion d'une valeur qui est pas un text")
	}

	if RT_GetType(debut_index_address) != TYPE_ENTIER || RT_GetType(fin_index_address) != TYPE_ENTIER{
		RT_MakeError("impossible de recuperer la portion qui on comme limitation des valeur non ENTIERE")
	}

	if RT_GetType(target) != TYPE_TEXT{
		RT_MakeError("impossible de stocker la portion dans une valeur non TEXT")
	}
	debut := RT_Byte_to_int(RT_Get_value(debut_index_address))
	fin := RT_Byte_to_int(RT_Get_value(fin_index_address))

	RT_Set_value(target, RT_Get_value(address)[debut:fin])


}

func RT_Set_List_Element(address RT_ARGUMENT,index_address RT_ARGUMENT,value_address RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(index_address)
	RT_Verify_Tape(value_address)


	data := RT_Get_value(address)
	for int(RT_Byte_to_int(RT_Get_value(index_address))) > len(data) - 1{
		data = append(data, byte(0))
	}

	data[int(RT_Byte_to_int(RT_Get_value(index_address)))] = RT_Get_value(value_address)[0]

	RT_Set_value(address,data)
}
func RT_Get_List_Element(address RT_ARGUMENT,index_address RT_ARGUMENT,target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(index_address)
	RT_Verify_Tape(target)

	for int(RT_Byte_to_int(RT_Get_value(index_address))) > len(RT_Get_value(address)) - 1{
		RT_Set_value(address, append(RT_Get_value(address),byte(0)))
	}

	data := RT_Get_value(address)[RT_Byte_to_int(RT_Get_value(index_address))]

	

	RT_Set_value(target, []byte{data})
}

func RT_QUITTER(address RT_ARGUMENT){
	RT_Verify_Tape(address)

	if RT_GetType(address) != TYPE_TEXT{
		panic("QUITTER doit avoir un TEXT")
	}

	panic(RT_Byte_to_string(RT_Get_value(address)))
}

func RT_OBTENIR_TYPE(address RT_ARGUMENT , target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(target)

	RT_Set_value(target , RT_Int_to_byte(int64(RT_GetType(address))))
}

func RT_Int_to_byte(value int64) []byte{

	buffer := make([]byte, 8)
	// I don't know what is a Uint64
	binary.LittleEndian.PutUint64(buffer, uint64(value))
	return buffer
}
func RT_String_to_byte(value string) []byte{
 	return []byte(value) //this is realy easy
}
func RT_Byte_to_string (value []byte) string{
	return string(value) // this is even eazier
}
func RT_MakeError(error string) RT_Error{
	panic("error " + error)
}
func RT_Afficher(address RT_ARGUMENT){//basic print fonc
	RT_Verify_Tape(address)
	fmt.Println(RT_Byte_to_string(RT_Get_value(address)))
}
func RT_Byte_to_int(value []byte) int64{
	data := value
	for 8 > len(data) - 1{
		data = append(data, byte(0))
	}
	return int64(binary.LittleEndian.Uint64(data))
}
func RT_AJOUTER(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a + b))
}
func RT_SOUSTRAIRE(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a - b))
}
func RT_MULTIPLIER(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a * b))
}
func RT_DIVISER_ENTIER(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(int64(a / b)))
}
func RT_Bool_to_byte(value bool) []byte {
    if value {
        return []byte{1}
    }
    return []byte{0}
}
func RT_Byte_to_bool(value []byte) bool {
    return len(value) > 0 && value[0] != 0
}
func RT_BOOLEEN_ET(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a && b))
}
func RT_BOOLEEN_OU(valeurA RT_ARGUMENT, valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a || b))
}
func RT_BOOLEEN_NON(valeurA RT_ARGUMENT,  sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	RT_Set_value(sortie,RT_Bool_to_byte(!a))
}
func RT_CONDITION_EGAL(valeurA RT_ARGUMENT , valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	if RT_GetType(valeurA) == RT_GetType(valeurB){
		switch RT_GetType(valeurA){
		case TYPE_ENTIER:
			a:= RT_Byte_to_int(RT_Get_value(valeurA))
			b:= RT_Byte_to_int(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a == b))
		case TYPE_BOOLEEN:
			a:= RT_Byte_to_bool(RT_Get_value(valeurA))
			b:= RT_Byte_to_bool(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a == b))
		case TYPE_TEXT:
			a:= RT_Byte_to_string(RT_Get_value(valeurA))
			b:= RT_Byte_to_string(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a == b))
		case TYPE_CHARATER:
			a := RT_Get_value(valeurA)[0]
			b := RT_Get_value(valeurB)[0]
			RT_Set_value(sortie, RT_Bool_to_byte(a == b))
		}
	}else{
		RT_MakeError("imposible de comparer deux type different")
	}
}
func RT_CONDITION_SUPERIEURE(valeurA RT_ARGUMENT , valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	if RT_GetType(valeurA) == RT_GetType(valeurB){
		switch RT_GetType(valeurA){
		case TYPE_ENTIER:
			a:= RT_Byte_to_int(RT_Get_value(valeurA))
			b:= RT_Byte_to_int(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a > b))
		}
	}
}
func RT_CONDITION_INFERIEURE(valeurA RT_ARGUMENT , valeurB RT_ARGUMENT, sortie RT_ARGUMENT){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	if RT_GetType(valeurA) == RT_GetType(valeurB){
		switch RT_GetType(valeurA){
		case TYPE_ENTIER:
			a:= RT_Byte_to_int(RT_Get_value(valeurA))
			b:= RT_Byte_to_int(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a < b))
		}
	}
}
func RT_IMPRIMER(address RT_ARGUMENT){
	RT_Verify_Tape(address)

	fmt.Print(RT_Byte_to_string(RT_Get_value(address)))
}
func RT_POP(list *[]RT_MemCase) RT_MemCase {
    if len(*list) == 0 {
        panic("cannot POP an empty list")
    }
    last := (*list)[len(*list)-1]
    *list = (*list)[:len(*list)-1]
    return last
}
func RT_EMPILER_ARGUMENT(address RT_ARGUMENT){
	RT_Verify_Tape(address)
	a:= RT_GET_CASE(address)
	RT_ARG_STACK = append(RT_ARG_STACK, a)
}
func RT_DEPILER_ARGUMENT(address RT_ARGUMENT){
	RT_Verify_Tape(address)
	if !address.IsAddress{
		RT_MakeError("immposible de depiler une valeur immediate")
	}
	a:= RT_POP(&RT_ARG_STACK)
	RT_SET_CASE(address,a)
}
func RT_EMPILER(address RT_ARGUMENT){
	RT_Verify_Tape(address)
	a:= RT_GET_CASE(address)
	RT_STACK = append(RT_STACK, a)
}
func RT_DEPILER(address RT_ARGUMENT){
	RT_Verify_Tape(address)
	if !address.IsAddress{
		RT_MakeError("immposible de depiler une valeur immediate")
	}

	a:= RT_POP(&RT_STACK)
	RT_SET_CASE(address,a)
}
func RT_PRO_ADDRESSE_LIBRE() int {
    for i, v := range RT_Allouer {
        if !v {
            return i
        }
    }
	RT_MakeError("Memoire plaine ,\n imposible d'assigner une nouvelle variable")
    return -1 // Aucun élément false
}
func RT_copy(addressA RT_ARGUMENT,addressB RT_ARGUMENT){
	RT_Verify_Tape(addressA)
	RT_Verify_Tape(addressB)
	RT_Set_value(addressB,RT_Get_value(addressA))
}

func RT_LIBERATION(address RT_ARGUMENT){ //libere et reinitialise la case
	RT_Verify_Tape(address)

	RT_LIBERER(address)
	RT_Set_type(address, TYPE_NULL)
	RT_EFFACER(address)
}

func RT_ALLOUER(address RT_ARGUMENT){
	RT_Verify_Tape(address)

	if !address.IsAddress{
		RT_MakeError("imposible d'allouer une valeur immediate")
	}

	RT_Allouer[address.Address] = true
}

func RT_ENTRER_SCOPE() {
    RT_SCOPE_START = append(
        RT_SCOPE_START,
        RT_LAST_ELEMENT_IN_SCOPE,
    )
}

func RT_LOCAL(address RT_ARGUMENT){//aloue une address et stoke la dans scope
	RT_ALLOUER(address)

	if !address.IsAddress{
		RT_MakeError("imposible de créer une variable dont l'addresse est une valeur immediate")
	}

	RT_LAST_ELEMENT_IN_SCOPE++
	RT_SCOPE[RT_LAST_ELEMENT_IN_SCOPE] = address.Address
}

func RT_RETOUR() {
    n := len(RT_SCOPE_START)

    if n == 0 {
        panic("Aucune portée ouverte")
    }

    debut := RT_SCOPE_START[n-1]
    RT_SCOPE_START = RT_SCOPE_START[:n-1]

    for RT_LAST_ELEMENT_IN_SCOPE > debut {
        RT_LIBERATION(RT_MAKE_ADDRESS(RT_SCOPE[RT_LAST_ELEMENT_IN_SCOPE]))
        RT_LAST_ELEMENT_IN_SCOPE--
    }
}

func RT_LIBERER(address RT_ARGUMENT){
	RT_Verify_Tape(address)

	if !address.IsAddress{
		RT_MakeError("imposible de liberer une valeur immediate")
	}

	RT_Allouer[address.Address] = false
}
func RT_test_SI(address RT_ARGUMENT)bool{
	RT_Verify_Tape(address)
	return RT_Byte_to_bool(RT_Get_value(address))
} //coter runtime
func RT_test_SINON(address RT_ARGUMENT)bool{
	RT_Verify_Tape(address)
	return !RT_Byte_to_bool(RT_Get_value(address))
}

func RT_MAKE_ADDRESS(address int) RT_ARGUMENT{
	return  RT_ARGUMENT{
				IsAddress: true,
				Address: address,
				Immediate: BASE_CASE,
			}
}
func RT_MAKE_IMMEDIATE(Type int , Value []byte) RT_ARGUMENT{
	return  RT_ARGUMENT{
				IsAddress: false,
				Address: 0,
				Immediate: RT_MemCase{
					StorageType: int8(Type),
					Value: Value,
				},
			}
}


//non valid line
func CSM_QUOTE()int{
RT_ENTRER_SCOPE()
RT_Const_maker("Q_source", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_source"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Q_source"))
RT_Const_maker("Q_resultat", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_resultat"))
RT_Set_type(RT_GET_CONST("Q_resultat"),4)
RT_Set_value(RT_GET_CONST("Q_resultat"),RT_String_to_byte("\""))
RT_Const_maker("Q_guillemet", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_guillemet"))
RT_Set_type(RT_GET_CONST("Q_guillemet"),4)
RT_Set_value(RT_GET_CONST("Q_guillemet"),RT_String_to_byte("\""))
RT_Const_maker("Q_slash", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_slash"))
RT_Set_type(RT_GET_CONST("Q_slash"),4)
RT_Set_value(RT_GET_CONST("Q_slash"),RT_String_to_byte("\\"))
RT_Const_maker("Q_taille", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_taille"))
RT_Set_type(RT_GET_CONST("Q_taille"),1)
RT_LONGEUR(RT_GET_CONST("Q_source"),RT_GET_CONST("Q_taille"))
RT_Const_maker("Q_index", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_index"))
RT_Set_type(RT_GET_CONST("Q_index"),1)
RT_Set_value(RT_GET_CONST("Q_index"),RT_Int_to_byte(int64(0)))
RT_Const_maker("Q_fin", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_fin"))
RT_Set_type(RT_GET_CONST("Q_fin"),1)
RT_Const_maker("Q_un", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_un"))
RT_Set_type(RT_GET_CONST("Q_un"),1)
RT_Set_value(RT_GET_CONST("Q_un"),RT_Int_to_byte(int64(1)))
RT_Const_maker("Q_octet", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_octet"))
RT_Set_type(RT_GET_CONST("Q_octet"),4)
RT_Const_maker("Q_test", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_test"))
RT_Set_type(RT_GET_CONST("Q_test"),3)
RT_Const_maker("Q_saut_ligne", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_saut_ligne"))
RT_Set_type(RT_GET_CONST("Q_saut_ligne"),4)
RT_Set_value(RT_GET_CONST("Q_saut_ligne"),RT_String_to_byte("\n"))
RT_Const_maker("Q_lettre_n", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Q_lettre_n"))
RT_Set_type(RT_GET_CONST("Q_lettre_n"),4)
RT_Set_value(RT_GET_CONST("Q_lettre_n"),RT_String_to_byte("n"))
for (true){
RT_CONDITION_EGAL(RT_GET_CONST("Q_index"),RT_GET_CONST("Q_taille"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
break;
}
RT_AJOUTER(RT_GET_CONST("Q_index"),RT_GET_CONST("Q_un"),RT_GET_CONST("Q_fin"))
RT_PORTION_TEXT(RT_GET_CONST("Q_source"),RT_GET_CONST("Q_index"),RT_GET_CONST("Q_fin"),RT_GET_CONST("Q_octet"))
//non valid line
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_guillemet"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
}
//non valid line
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
}
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_saut_ligne"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
RT_copy(RT_GET_CONST("Q_lettre_n"),RT_GET_CONST("Q_octet"))
}
//non valid line
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_resultat"))
RT_AJOUTER(RT_GET_CONST("Q_index"),RT_GET_CONST("Q_un"),RT_GET_CONST("Q_index"))
}
//non valid line
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_guillemet"),RT_GET_CONST("Q_resultat"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Q_resultat"))
RT_RETOUR()
return 1
}
func CSM_VERIFIER()int{
RT_ENTRER_SCOPE()
RT_Const_maker("VERIF_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("VERIF_TYPE"))
RT_Const_maker("VERIF_CIBLE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("VERIF_CIBLE"))
RT_Const_maker("TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("TYPE"))
RT_Set_type(RT_GET_CONST("TYPE"),1)
RT_Const_maker("VERIFIER_Verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("VERIFIER_Verificateur"))
RT_Set_type(RT_GET_CONST("VERIFIER_Verificateur"),3)
RT_DEPILER_ARGUMENT(RT_GET_CONST("VERIF_TYPE"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("VERIF_CIBLE"))
RT_OBTENIR_TYPE(RT_GET_CONST("VERIF_CIBLE"),RT_GET_CONST("TYPE"))
RT_CONDITION_EGAL(RT_GET_CONST("TYPE"),RT_GET_CONST("VERIF_TYPE"),RT_GET_CONST("VERIFIER_Verificateur"))
if RT_test_SINON(RT_GET_CONST("VERIFIER_Verificateur")){
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("MAUVAIS TYPE"))
RT_QUITTER(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_IMMEDIATE()int{
RT_ENTRER_SCOPE()
RT_Const_maker("Immediate_argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_argument_type"))
RT_Const_maker("Immediate_ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_argument_type"))
RT_Const_maker("Immediate_verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_verificateur"))
RT_Set_type(RT_GET_CONST("Immediate_verificateur"),3)
RT_Const_maker("TYPE_VALEUR_ENTIER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("TYPE_VALEUR_ENTIER"))
RT_Set_type(RT_GET_CONST("TYPE_VALEUR_ENTIER"),1)
RT_Set_value(RT_GET_CONST("TYPE_VALEUR_ENTIER"),RT_Int_to_byte(int64(1)))
RT_Const_maker("Immediate_TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_TEXT"))
RT_Set_type(RT_GET_CONST("Immediate_TEXT"),4)
RT_Set_value(RT_GET_CONST("Immediate_TEXT"),RT_String_to_byte("RT_Int_to_byte(255)"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
RT_Const_maker("Immediate_FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_FUSION"))
RT_Set_type(RT_GET_CONST("Immediate_FUSION"),4)
RT_Const_maker("Immediate_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Immediate_TYPE"))
RT_Set_type(RT_GET_CONST("Immediate_TYPE"),1)
RT_CONDITION_EGAL(RT_GET_CONST("Immediate_argument_type"),RT_GET_CONST("TYPE_VALEUR_ENTIER"),RT_GET_CONST("Immediate_verificateur"))
if RT_test_SI(RT_GET_CONST("Immediate_verificateur")){
RT_Set_value(RT_GET_CONST("Immediate_TYPE"),RT_Int_to_byte(int64(1)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_TEXT"),RT_String_to_byte("RT_Int_to_byte(int64("))
RT_Set_type(RT_GET_CONST("Immediate_FUSION"),1)
RT_copy(RT_GET_CONST("Immediate_ARGUMENT_value"),RT_GET_CONST("Immediate_FUSION"))
RT_Convert(RT_GET_CONST("Immediate_FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte("))"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("TYPE_VALEUR_ENTIER"))
RT_Const_maker("TYPE_VALEUR_TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("TYPE_VALEUR_TEXT"))
RT_Set_type(RT_GET_CONST("TYPE_VALEUR_TEXT"),1)
RT_Set_value(RT_GET_CONST("TYPE_VALEUR_TEXT"),RT_Int_to_byte(int64(4)))
RT_CONDITION_EGAL(RT_GET_CONST("Immediate_argument_type"),RT_GET_CONST("TYPE_VALEUR_TEXT"),RT_GET_CONST("Immediate_verificateur"))
if RT_test_SI(RT_GET_CONST("Immediate_verificateur")){
RT_Set_value(RT_GET_CONST("Immediate_TYPE"),RT_Int_to_byte(int64(4)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_TEXT"),RT_String_to_byte("RT_String_to_byte("))
RT_copy(RT_GET_CONST("Immediate_ARGUMENT_value"),RT_GET_CONST("Immediate_FUSION"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_FUSION"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("TYPE_VALEUR_TEXT"))
RT_Const_maker("TYPE_VALEUR_CARATERE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("TYPE_VALEUR_CARATERE"))
RT_Set_type(RT_GET_CONST("TYPE_VALEUR_CARATERE"),1)
RT_Set_value(RT_GET_CONST("TYPE_VALEUR_CARATERE"),RT_Int_to_byte(int64(2)))
RT_CONDITION_EGAL(RT_GET_CONST("Immediate_argument_type"),RT_GET_CONST("TYPE_VALEUR_CARATERE"),RT_GET_CONST("Immediate_verificateur"))
if RT_test_SI(RT_GET_CONST("Immediate_verificateur")){
RT_Set_value(RT_GET_CONST("Immediate_TYPE"),RT_Int_to_byte(int64(2)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_TEXT"),RT_String_to_byte("[]byte{"))
RT_Set_type(RT_GET_CONST("Immediate_FUSION"),2)
RT_copy(RT_GET_CONST("Immediate_ARGUMENT_value"),RT_GET_CONST("Immediate_FUSION"))
RT_Set_type(RT_GET_CONST("Immediate_FUSION"),1)
RT_Convert(RT_GET_CONST("Immediate_FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte("}"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("TYPE_VALEUR_CARATERE"))
RT_Const_maker("TYPE_BOOLEEN", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("TYPE_BOOLEEN"))
RT_Set_type(RT_GET_CONST("TYPE_BOOLEEN"),1)
RT_Set_value(RT_GET_CONST("TYPE_BOOLEEN"),RT_Int_to_byte(int64(3)))
RT_CONDITION_EGAL(RT_GET_CONST("Immediate_argument_type"),RT_GET_CONST("TYPE_BOOLEEN"),RT_GET_CONST("Immediate_verificateur"))
if RT_test_SI(RT_GET_CONST("Immediate_verificateur")){
RT_Set_value(RT_GET_CONST("Immediate_TYPE"),RT_Int_to_byte(int64(3)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_TEXT"),RT_String_to_byte("RT_Bool_to_byte("))
RT_Const_maker("M_temp", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("M_temp"))
RT_Set_type(RT_GET_CONST("M_temp"),3)
RT_copy(RT_GET_CONST("Immediate_ARGUMENT_value"),RT_GET_CONST("M_temp"))
if RT_test_SI(RT_GET_CONST("M_temp")){
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte("true"))
}else{
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte("false"))
}
RT_LIBERATION(RT_GET_CONST("M_temp"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_Set_value(RT_GET_CONST("Immediate_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("Immediate_TEXT"),RT_GET_CONST("Immediate_FUSION"),RT_GET_CONST("Immediate_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Immediate_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("TYPE_BOOLEEN"))
RT_RETOUR()
return 1
}
func CSM_ADRESS()int{
RT_ENTRER_SCOPE()
RT_Const_maker("ADDRESS_argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_argument_type"))
RT_Const_maker("ADDRESS_ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_argument_type"))
RT_Const_maker("ADDRESS_verification", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_verification"))
RT_Set_type(RT_GET_CONST("ADDRESS_verification"),3)
RT_Const_maker("AGRS_TYPE_CONST", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("AGRS_TYPE_CONST"))
RT_Set_type(RT_GET_CONST("AGRS_TYPE_CONST"),1)
RT_Set_value(RT_GET_CONST("AGRS_TYPE_CONST"),RT_Int_to_byte(int64(7)))
RT_Const_maker("AGRS_TYPE_ADDRESS", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("AGRS_TYPE_ADDRESS"))
RT_Set_type(RT_GET_CONST("AGRS_TYPE_ADDRESS"),1)
RT_Set_value(RT_GET_CONST("AGRS_TYPE_ADDRESS"),RT_Int_to_byte(int64(1)))
RT_Const_maker("ARGS_TYPE_IMMEDIATE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ARGS_TYPE_IMMEDIATE"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_IMMEDIATE"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_IMMEDIATE"),RT_Int_to_byte(int64(10)))
RT_Const_maker("ADDRESS_TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_type(RT_GET_CONST("ADDRESS_TEXT"),4)
RT_Set_value(RT_GET_CONST("ADDRESS_TEXT"),RT_String_to_byte("0"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
RT_Const_maker("ADDRESS_FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_FUSION"))
RT_Set_type(RT_GET_CONST("ADDRESS_FUSION"),4)
RT_Const_maker("ADDRESS_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_TYPE"))
RT_Set_type(RT_GET_CONST("ADDRESS_TYPE"),1)
RT_CONDITION_EGAL(RT_GET_CONST("ADDRESS_argument_type"),RT_GET_CONST("AGRS_TYPE_CONST"),RT_GET_CONST("ADDRESS_verification"))
if RT_test_SI(RT_GET_CONST("ADDRESS_verification")){
RT_Set_value(RT_GET_CONST("ADDRESS_TYPE"),RT_Int_to_byte(int64(4)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_value(RT_GET_CONST("ADDRESS_TEXT"),RT_String_to_byte("RT_GET_CONST("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_value(RT_GET_CONST("ADDRESS_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
}
RT_CONDITION_EGAL(RT_GET_CONST("ADDRESS_argument_type"),RT_GET_CONST("AGRS_TYPE_ADDRESS"),RT_GET_CONST("ADDRESS_verification"))
if RT_test_SI(RT_GET_CONST("ADDRESS_verification")){
RT_Set_value(RT_GET_CONST("ADDRESS_TYPE"),RT_Int_to_byte(int64(1)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_type(RT_GET_CONST("ADDRESS_FUSION"),1)
RT_copy(RT_GET_CONST("ADDRESS_ARGUMENT_value"),RT_GET_CONST("ADDRESS_FUSION"))
RT_Convert(RT_GET_CONST("ADDRESS_FUSION"),4)
RT_Set_value(RT_GET_CONST("ADDRESS_TEXT"),RT_String_to_byte("RT_MAKE_ADDRESS("))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_value(RT_GET_CONST("ADDRESS_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
}
RT_Const_maker("ADDRESS_IMMEDIATE_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"))
RT_Set_type(RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"),1)
RT_CONDITION_EGAL(RT_GET_CONST("ADDRESS_argument_type"),RT_GET_CONST("ARGS_TYPE_IMMEDIATE"),RT_GET_CONST("ADDRESS_verification"))
if RT_test_SI(RT_GET_CONST("ADDRESS_verification")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
RT_OBTENIR_TYPE(RT_GET_CONST("ADDRESS_ARGUMENT_value"),RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_ARGUMENT_value"))
CSM_IMMEDIATE()
RT_Set_value(RT_GET_CONST("ADDRESS_TEXT"),RT_String_to_byte("RT_MAKE_IMMEDIATE("))
RT_Convert(RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"),4)
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_IMMEDIATE_TYPE"),RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_value(RT_GET_CONST("ADDRESS_FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("ADDRESS_FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_Set_value(RT_GET_CONST("ADDRESS_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("ADDRESS_TEXT"),RT_GET_CONST("ADDRESS_FUSION"),RT_GET_CONST("ADDRESS_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("ADDRESS_TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_Mettre_second()int{
RT_ENTRER_SCOPE()
RT_Const_maker("Mettre_second_argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_argument_type"))
RT_Const_maker("Mettre_second_ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_argument_type"))
RT_Const_maker("Mettre_second_verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_verificateur"))
RT_Set_type(RT_GET_CONST("Mettre_second_verificateur"),3)
RT_Const_maker("ARGS_TYPE_VALEUR_ENTIER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),RT_Int_to_byte(int64(5)))
RT_Const_maker("Mettre_second_TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_type(RT_GET_CONST("Mettre_second_TEXT"),4)
RT_Set_value(RT_GET_CONST("Mettre_second_TEXT"),RT_String_to_byte("RT_Int_to_byte(255)"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
RT_Const_maker("Mettre_second_FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_FUSION"))
RT_Set_type(RT_GET_CONST("Mettre_second_FUSION"),4)
RT_Const_maker("Mettre_second_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Mettre_second_TYPE"))
RT_Set_type(RT_GET_CONST("Mettre_second_TYPE"),1)
RT_CONDITION_EGAL(RT_GET_CONST("Mettre_second_argument_type"),RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),RT_GET_CONST("Mettre_second_verificateur"))
if RT_test_SI(RT_GET_CONST("Mettre_second_verificateur")){
RT_Set_value(RT_GET_CONST("Mettre_second_TYPE"),RT_Int_to_byte(int64(1)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_TEXT"),RT_String_to_byte("RT_Int_to_byte(int64("))
RT_Set_type(RT_GET_CONST("Mettre_second_FUSION"),1)
RT_copy(RT_GET_CONST("Mettre_second_ARGUMENT_value"),RT_GET_CONST("Mettre_second_FUSION"))
RT_Convert(RT_GET_CONST("Mettre_second_FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte("))"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"))
RT_Const_maker("ARGS_TYPE_VALEUR_TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("ARGS_TYPE_VALEUR_TEXT"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_VALEUR_TEXT"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_VALEUR_TEXT"),RT_Int_to_byte(int64(6)))
RT_CONDITION_EGAL(RT_GET_CONST("Mettre_second_argument_type"),RT_GET_CONST("ARGS_TYPE_VALEUR_TEXT"),RT_GET_CONST("Mettre_second_verificateur"))
if RT_test_SI(RT_GET_CONST("Mettre_second_verificateur")){
RT_Set_value(RT_GET_CONST("Mettre_second_TYPE"),RT_Int_to_byte(int64(4)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_TEXT"),RT_String_to_byte("RT_String_to_byte("))
RT_copy(RT_GET_CONST("Mettre_second_ARGUMENT_value"),RT_GET_CONST("Mettre_second_FUSION"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_FUSION"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("ARGS_TYPE_VALEUR_TEXT"))
RT_Const_maker("ARGS_TYPE_VALEUR_CARATERE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("ARGS_TYPE_VALEUR_CARATERE"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_VALEUR_CARATERE"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_VALEUR_CARATERE"),RT_Int_to_byte(int64(8)))
RT_CONDITION_EGAL(RT_GET_CONST("Mettre_second_argument_type"),RT_GET_CONST("ARGS_TYPE_VALEUR_CARATERE"),RT_GET_CONST("Mettre_second_verificateur"))
if RT_test_SI(RT_GET_CONST("Mettre_second_verificateur")){
RT_Set_value(RT_GET_CONST("Mettre_second_TYPE"),RT_Int_to_byte(int64(2)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_TEXT"),RT_String_to_byte("[]byte{"))
RT_Set_type(RT_GET_CONST("Mettre_second_FUSION"),2)
RT_copy(RT_GET_CONST("Mettre_second_ARGUMENT_value"),RT_GET_CONST("Mettre_second_FUSION"))
RT_Set_type(RT_GET_CONST("Mettre_second_FUSION"),1)
RT_Convert(RT_GET_CONST("Mettre_second_FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte("}"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("ARGS_TYPE_VALEUR_CARATERE"))
RT_Const_maker("ARGS_TYPE_BOOLEEN", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("ARGS_TYPE_BOOLEEN"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_BOOLEEN"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_BOOLEEN"),RT_Int_to_byte(int64(9)))
RT_CONDITION_EGAL(RT_GET_CONST("Mettre_second_argument_type"),RT_GET_CONST("ARGS_TYPE_BOOLEEN"),RT_GET_CONST("Mettre_second_verificateur"))
if RT_test_SI(RT_GET_CONST("Mettre_second_verificateur")){
RT_Set_value(RT_GET_CONST("Mettre_second_TYPE"),RT_Int_to_byte(int64(3)))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TYPE"))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_TEXT"),RT_String_to_byte("RT_Bool_to_byte("))
RT_Const_maker("M_temp", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("M_temp"))
RT_Set_type(RT_GET_CONST("M_temp"),3)
RT_copy(RT_GET_CONST("Mettre_second_ARGUMENT_value"),RT_GET_CONST("M_temp"))
if RT_test_SI(RT_GET_CONST("M_temp")){
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte("true"))
}else{
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte("false"))
}
RT_LIBERATION(RT_GET_CONST("M_temp"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_Set_value(RT_GET_CONST("Mettre_second_FUSION"),RT_String_to_byte(")"))
RT_FUSION_TEXT(RT_GET_CONST("Mettre_second_TEXT"),RT_GET_CONST("Mettre_second_FUSION"),RT_GET_CONST("Mettre_second_TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Mettre_second_TEXT"))
}
RT_LIBERATION(RT_GET_CONST("ARGS_TYPE_BOOLEEN"))
RT_RETOUR()
return 1
}
func CSM_CONST()int{
RT_ENTRER_SCOPE()
RT_Const_maker("CONST_verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("CONST_verificateur"))
RT_Set_type(RT_GET_CONST("CONST_verificateur"),3)
RT_Const_maker("ARGS_PRO_ADDRESSE_LIBRE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ARGS_PRO_ADDRESSE_LIBRE"))
RT_Set_type(RT_GET_CONST("ARGS_PRO_ADDRESSE_LIBRE"),1)
RT_Set_value(RT_GET_CONST("ARGS_PRO_ADDRESSE_LIBRE"),RT_Int_to_byte(int64(2)))
RT_CONDITION_EGAL(RT_GET_CONST("Second_args_type"),RT_GET_CONST("ARGS_PRO_ADDRESSE_LIBRE"),RT_GET_CONST("CONST_verificateur"))
if RT_test_SI(RT_GET_CONST("CONST_verificateur")){
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Const_maker("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(", RT_PRO_ADDRESSE_LIBRE())\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}else{
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Const_maker("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(", "))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_MEMSIZE()int{
RT_ENTRER_SCOPE()
RT_Const_maker("MEMSIZE_verifier", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("MEMSIZE_verifier"))
RT_Set_type(RT_GET_CONST("MEMSIZE_verifier"),3)
RT_Const_maker("ARGS_TYPE_VALEUR_ENTIER", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"))
RT_Set_type(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),1)
RT_Set_value(RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),RT_Int_to_byte(int64(5)))
RT_CONDITION_EGAL(RT_GET_CONST("First_args_type"),RT_GET_CONST("ARGS_TYPE_VALEUR_ENTIER"),RT_GET_CONST("MEMSIZE_verifier"))
if RT_test_SI(RT_GET_CONST("MEMSIZE_verifier")){
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Make_Mem("))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
if RT_test_SINON(RT_GET_CONST("MEMSIZE_verifier")){
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("//TAILLE MEMOIRE DOIS AVOIRE UNE VALEUR ENTIERE\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_TYPE()int{
RT_ENTRER_SCOPE()
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Set_type("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_METTRE()int{
RT_ENTRER_SCOPE()
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Set_value("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_Mettre_second()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_FONC()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("func CSM_"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte("()int{\nRT_ENTRER_SCOPE()\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_EXECUTER()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("CSM_"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte("()\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_SI()int{
RT_ENTRER_SCOPE()
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("if RT_test_SI("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte("){\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_SINON()int{
RT_ENTRER_SCOPE()
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("if RT_test_SINON("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte("){\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_CONVERTIRE()int{
RT_ENTRER_SCOPE()
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Convert("))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_UNE_OPERATION()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_TROIS_OPERATION()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_DEUX_OPERATION()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_GOFUNC()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte("()\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_QUATRE_OPERATION()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(","))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Forths_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Forths_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("FUSION"),RT_String_to_byte(")\n"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_Transform()int{
RT_ENTRER_SCOPE()
//non valid line
RT_Const_maker("Instruction_Type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Instruction_Type"))
RT_Const_maker("First_args_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("First_args_type"))
RT_Const_maker("Second_args_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Second_args_type"))
RT_Const_maker("Third_args_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Third_args_type"))
RT_Const_maker("Forths_args_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Forths_args_type"))
RT_Const_maker("First_args_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("First_args_value"))
RT_Const_maker("Second_args_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Second_args_value"))
RT_Const_maker("Third_args_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Third_args_value"))
RT_Const_maker("Forths_args_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Forths_args_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Instruction_Type"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Third_args_type"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Forths_args_type"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Third_args_value"))
RT_DEPILER_ARGUMENT(RT_GET_CONST("Forths_args_value"))
RT_Const_maker("Verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("Verificateur"))
RT_Set_type(RT_GET_CONST("Verificateur"),3)
RT_Const_maker("TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("TEXT"),4)
RT_Const_maker("FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_GET_CONST("FUSION"))
RT_Set_type(RT_GET_CONST("FUSION"),4)
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("//non valid line\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
//non valid line
RT_Const_maker("INSTRUCTION_CONST", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CONST"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CONST"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CONST"),RT_Int_to_byte(int64(1)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CONST"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CONST()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CONST"))
RT_Const_maker("INSTRUCTION_EXECUTION", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_EXECUTION"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_EXECUTION"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_EXECUTION"),RT_Int_to_byte(int64(33)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_EXECUTION"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("func main(){\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_EXECUTION"))
RT_Const_maker("EOF", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("EOF"))
RT_Set_type(RT_GET_CONST("EOF"),1)
RT_Set_value(RT_GET_CONST("EOF"),RT_Int_to_byte(int64(34)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("EOF"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("}"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("EOF"))
RT_Const_maker("INSTRUCTION_MEMSIZE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_MEMSIZE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_MEMSIZE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_MEMSIZE"),RT_Int_to_byte(int64(15)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_MEMSIZE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_MEMSIZE()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_MEMSIZE"))
RT_Const_maker("INSTRUCTION_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_TYPE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_TYPE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_TYPE"),RT_Int_to_byte(int64(2)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_TYPE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_TYPE()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_TYPE"))
RT_Const_maker("INSTRUCTION_METTRE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_METTRE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_METTRE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_METTRE"),RT_Int_to_byte(int64(3)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_METTRE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_METTRE()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_METTRE"))
RT_Const_maker("INSTRUCTION_AFFICHER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_AFFICHER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_AFFICHER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_AFFICHER"),RT_Int_to_byte(int64(4)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_AFFICHER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Afficher("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_AFFICHER"))
RT_Const_maker("INSTRUCTION_IMPRIMER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_IMPRIMER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_IMPRIMER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_IMPRIMER"),RT_Int_to_byte(int64(5)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_IMPRIMER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_IMPRIMER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_IMPRIMER"))
RT_Const_maker("INSTRUCTION_FONC", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_FONC"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_FONC"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_FONC"),RT_Int_to_byte(int64(16)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_FONC"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_FONC()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_FONC"))
RT_Const_maker("INSTRUCTION_RETOUR", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_RETOUR"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_RETOUR"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_RETOUR"),RT_Int_to_byte(int64(17)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_RETOUR"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_RETOUR()\nreturn 1\n}\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_RETOUR"))
RT_Const_maker("INSTRUCTION_EXECUTER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_EXECUTER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_EXECUTER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_EXECUTER"),RT_Int_to_byte(int64(23)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_EXECUTER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_EXECUTER()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_EXECUTER"))
RT_Const_maker("INSTRUCTION_SI", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_SI"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_SI"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_SI"),RT_Int_to_byte(int64(19)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_SI"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_SI()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_SI"))
RT_Const_maker("INSTRUCTION_SINON", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_SINON"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_SINON"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_SINON"),RT_Int_to_byte(int64(20)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_SINON"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_SINON()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_SINON"))
RT_Const_maker("INSTRUCTION_FIN", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_FIN"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_FIN"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_FIN"),RT_Int_to_byte(int64(21)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_FIN"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("}\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_FIN"))
RT_Const_maker("INSTRUCTION_REPETER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_REPETER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_REPETER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_REPETER"),RT_Int_to_byte(int64(31)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_REPETER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("for (true){\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_REPETER"))
RT_Const_maker("INSTRUCTION_SAUT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_SAUT"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_SAUT"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_SAUT"),RT_Int_to_byte(int64(35)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_SAUT"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("break;\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_SAUT"))
RT_Const_maker("INSTRUCTION_FIN_REPETER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_FIN_REPETER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_FIN_REPETER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_FIN_REPETER"),RT_Int_to_byte(int64(32)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_FIN_REPETER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("}\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_FIN_REPETER"))
RT_Const_maker("INSTRUCTION_COPIER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_COPIER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_COPIER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_COPIER"),RT_Int_to_byte(int64(36)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_COPIER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_copy("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_COPIER"))
RT_Const_maker("INSTRUCTION_CONVERTIRE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CONVERTIRE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CONVERTIRE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CONVERTIRE"),RT_Int_to_byte(int64(30)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CONVERTIRE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CONVERTIRE()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CONVERTIRE"))
RT_Const_maker("INSTRUCTION_AJOUTER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_AJOUTER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_AJOUTER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_AJOUTER"),RT_Int_to_byte(int64(11)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_AJOUTER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_AJOUTER("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_AJOUTER"))
RT_Const_maker("INSTRUCTION_SOUSTRAIRE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_SOUSTRAIRE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_SOUSTRAIRE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_SOUSTRAIRE"),RT_Int_to_byte(int64(12)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_SOUSTRAIRE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_SOUSTRAIRE("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_SOUSTRAIRE"))
RT_Const_maker("INSTRUCTION_MULTIPLIER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_MULTIPLIER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_MULTIPLIER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_MULTIPLIER"),RT_Int_to_byte(int64(13)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_MULTIPLIER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_MULTIPLIER("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_MULTIPLIER"))
RT_Const_maker("INSTRUCTION_DIVISER_ENTIER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_DIVISER_ENTIER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_DIVISER_ENTIER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_DIVISER_ENTIER"),RT_Int_to_byte(int64(14)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_DIVISER_ENTIER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DIVISER_ENTIER("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_DIVISER_ENTIER"))
RT_Const_maker("INSTRUCTION_CONDITION_EGAL", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CONDITION_EGAL"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CONDITION_EGAL"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CONDITION_EGAL"),RT_Int_to_byte(int64(18)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CONDITION_EGAL"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_EGAL("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CONDITION_EGAL"))
RT_Const_maker("INSTRUCTION_CONDITION_INFERIEURE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CONDITION_INFERIEURE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CONDITION_INFERIEURE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CONDITION_INFERIEURE"),RT_Int_to_byte(int64(7)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CONDITION_INFERIEURE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_INFERIEURE("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CONDITION_INFERIEURE"))
RT_Const_maker("INSTRUCTION_CONDITION_SUPERIEURE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CONDITION_SUPERIEURE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CONDITION_SUPERIEURE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CONDITION_SUPERIEURE"),RT_Int_to_byte(int64(6)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CONDITION_SUPERIEURE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_SUPERIEURE("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CONDITION_SUPERIEURE"))
RT_Const_maker("INSTRUCTION_BOOLEEN_ET", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_BOOLEEN_ET"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_BOOLEEN_ET"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_BOOLEEN_ET"),RT_Int_to_byte(int64(8)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_BOOLEEN_ET"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_ET("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_BOOLEEN_ET"))
RT_Const_maker("INSTRUCTION_BOOLEEN_OU", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_BOOLEEN_OU"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_BOOLEEN_OU"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_BOOLEEN_OU"),RT_Int_to_byte(int64(10)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_BOOLEEN_OU"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_OU("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_BOOLEEN_OU"))
RT_Const_maker("INSTRUCTION_BOOLEEN_NON", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_BOOLEEN_NON"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_BOOLEEN_NON"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_BOOLEEN_NON"),RT_Int_to_byte(int64(9)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_BOOLEEN_NON"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_NON("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_BOOLEEN_NON"))
RT_Const_maker("INSTRUCTION_EMPILER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_EMPILER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_EMPILER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_EMPILER"),RT_Int_to_byte(int64(26)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_EMPILER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EMPILER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_EMPILER"))
RT_Const_maker("INSTRUCTION_DEPILER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_DEPILER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_DEPILER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_DEPILER"),RT_Int_to_byte(int64(27)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_DEPILER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DEPILER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_DEPILER"))
RT_Const_maker("INSTRUCTION_EMPILER_ARGUMENT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_EMPILER_ARGUMENT"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_EMPILER_ARGUMENT"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_EMPILER_ARGUMENT"),RT_Int_to_byte(int64(24)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_EMPILER_ARGUMENT"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EMPILER_ARGUMENT("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_EMPILER_ARGUMENT"))
RT_Const_maker("INSTRUCTION_DEPILER_ARGUMENT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_DEPILER_ARGUMENT"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_DEPILER_ARGUMENT"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_DEPILER_ARGUMENT"),RT_Int_to_byte(int64(25)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_DEPILER_ARGUMENT"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DEPILER_ARGUMENT("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_DEPILER_ARGUMENT"))
RT_Const_maker("INSTRUCTION_ALLOUER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_ALLOUER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_ALLOUER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_ALLOUER"),RT_Int_to_byte(int64(28)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_ALLOUER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ALLOUER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_ALLOUER"))
RT_Const_maker("INSTRUCTION_LIBERER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_LIBERER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_LIBERER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_LIBERER"),RT_Int_to_byte(int64(29)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_LIBERER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIBERER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_LIBERER"))
RT_Const_maker("INSTRUCTION_CARATERE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_CARATERE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_CARATERE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_CARATERE"),RT_Int_to_byte(int64(22)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_CARATERE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CHARATER("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_CARATERE"))
RT_Const_maker("INSTRUCTION_ENTRER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_ENTRER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_ENTRER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_ENTRER"),RT_Int_to_byte(int64(37)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_ENTRER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ENTRER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_ENTRER"))
RT_Const_maker("INSTRUCTION_METTRE_LISTE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_METTRE_LISTE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_METTRE_LISTE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_METTRE_LISTE"),RT_Int_to_byte(int64(38)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_METTRE_LISTE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Set_List_Element("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_METTRE_LISTE"))
RT_Const_maker("INSTRUCTION_RECUPERER_LISTE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_RECUPERER_LISTE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_RECUPERER_LISTE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_RECUPERER_LISTE"),RT_Int_to_byte(int64(39)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_RECUPERER_LISTE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Get_List_Element("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_RECUPERER_LISTE"))
RT_Const_maker("INSTRUCTION_GOFUNC", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_GOFUNC"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_GOFUNC"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_GOFUNC"),RT_Int_to_byte(int64(40)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_GOFUNC"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_GOFUNC()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_GOFUNC"))
RT_Const_maker("INSTRUCTION_EFFACER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_EFFACER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_EFFACER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_EFFACER"),RT_Int_to_byte(int64(42)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_EFFACER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EFFACER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_EFFACER"))
RT_Const_maker("INSTRUCTION_LIRE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_LIRE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_LIRE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_LIRE"),RT_Int_to_byte(int64(41)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_LIRE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIRE_FICHIER("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_LIRE"))
RT_Const_maker("INSTRUCTION_ECRIRE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_ECRIRE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_ECRIRE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_ECRIRE"),RT_Int_to_byte(int64(43)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_ECRIRE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ECRIRE_FICHIER("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_ECRIRE"))
RT_Const_maker("INSTRUCTION_FUSIONER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_FUSIONER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_FUSIONER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_FUSIONER"),RT_Int_to_byte(int64(44)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_FUSIONER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_FUSION_TEXT("))
CSM_TROIS_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_FUSIONER"))
RT_Const_maker("INSTRUCTION_LONGUEUR", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_LONGUEUR"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_LONGUEUR"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_LONGUEUR"),RT_Int_to_byte(int64(45)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_LONGUEUR"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LONGEUR("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_LONGUEUR"))
RT_Const_maker("INSTRUCTION_PORTION", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_PORTION"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_PORTION"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_PORTION"),RT_Int_to_byte(int64(46)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_PORTION"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_PORTION_TEXT("))
CSM_QUATRE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_PORTION"))
RT_Const_maker("INSTRUCTION_LIBERATION", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_LIBERATION"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_LIBERATION"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_LIBERATION"),RT_Int_to_byte(int64(47)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_LIBERATION"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIBERATION("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_LIBERATION"))
RT_Const_maker("INSTRUCTION_OBTENIR_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_OBTENIR_TYPE"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_OBTENIR_TYPE"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_OBTENIR_TYPE"),RT_Int_to_byte(int64(48)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_OBTENIR_TYPE"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_OBTENIR_TYPE("))
CSM_DEUX_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_OBTENIR_TYPE"))
RT_Const_maker("INSTRUCTION_QUITTER", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_QUITTER"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_QUITTER"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_QUITTER"),RT_Int_to_byte(int64(49)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_QUITTER"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_QUITTER("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_QUITTER"))
RT_Const_maker("INSTRUCTION_AUTREMENT", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_AUTREMENT"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_AUTREMENT"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_AUTREMENT"),RT_Int_to_byte(int64(50)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_AUTREMENT"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("}else{\n"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_AUTREMENT"))
RT_Const_maker("INSTRUCTION_LOCAL", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("INSTRUCTION_LOCAL"))
RT_Set_type(RT_GET_CONST("INSTRUCTION_LOCAL"),1)
RT_Set_value(RT_GET_CONST("INSTRUCTION_LOCAL"),RT_Int_to_byte(int64(51)))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_GET_CONST("INSTRUCTION_LOCAL"),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LOCAL("))
CSM_UNE_OPERATION()
}
RT_LIBERATION(RT_GET_CONST("INSTRUCTION_LOCAL"))
RT_RETOUR()
return 1
}
//non valid line
