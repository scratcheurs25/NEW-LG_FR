package generator

import (
	"bytes"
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
type RT_CONST_SCOPE struct{
	const_list map[string]int
	before_scope []map[string]int
}

type RT_Cle struct {
    Type   int8
    Valeur string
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
	RT_Const_Scope RT_CONST_SCOPE
	RT_LAST_ELEMENT_IN_SCOPE int = 0
	RT_SCOPE_START []int
	BASE_CASE RT_MemCase = RT_MemCase{
			StorageType: 0,
			Value : []byte{},
		}
)
func RT_Make_Mem(size int){
	RT_Allouer = make([]bool, size)
	RT_Const_Scope.const_list = make(map[string]int)
	RT_Const_Scope.before_scope = make([]map[string]int, 0)
	RT_LAST_ELEMENT_IN_SCOPE = 0
	RT_SCOPE_START = nil

	RT_SCOPE = make([]int, size+1) // car il commence a 1
	RT_MEMORY_TAPE = make([]RT_MemCase, size)
}
func RT_Const_maker(name string,value int){
    RT_CONST_VAR[name] = value
}
func RT_Const_scope_maker(name string, value int){
	RT_Const_Scope.const_list[name] = value
}

func RT_GET_CONST(name string) RT_ARGUMENT{
	valeur,ok := RT_CONST_VAR[name]
	if !ok{RT_MakeError("constante non definie")}
	return RT_MAKE_ADDRESS(valeur)
}

func RT_Get_scope_const(name string) RT_ARGUMENT{
	valeur,ok := RT_Const_Scope.const_list[name]
	if !ok{RT_MakeError("constante non definie")}
	return RT_MAKE_ADDRESS(valeur)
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
	c := address.Immediate
	if address.IsAddress{
		c = RT_MEMORY_TAPE[address.Address]

	}
	c.Value = bytes.Clone(c.Value)
    return c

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
		default:
			final = RT_Get_value(address)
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
		default:
			final = RT_Get_value(address)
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
	default:
			final = RT_Get_value(address)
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
	default:
			final = RT_Get_value(address)
	}
	return final
}
func RT_CleSwitch(a RT_ARGUMENT) RT_Cle {
    return RT_Cle{
        RT_GetType(a),
        string(RT_Get_value(a)),
    }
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

	Which_value := RT_Byte_to_int(RT_Get_value(Which))
	if Which_value < 0{RT_MakeError("caratere a indice negtaif")}
	if int(Which_value) >= len(RT_Get_value(Where)) {RT_MakeError("imposible de lire un caratere en dehors d'un TEXT")}
	a:= RT_Byte_to_string(RT_Get_value(Where))[Which_value]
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
	if debut < 0 || fin < debut ||
    	fin > int64(len(RT_Get_value(address))) {
    	RT_MakeError("PORTION : indices invalides")
	}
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
	index := RT_Byte_to_int(RT_Get_value(index_address))
	if index < 0 {RT_MakeError("index invalide")}

	data[int(index)] = RT_Get_value(value_address)[0]

	RT_Set_value(address,data)
}
func RT_Get_List_Element(address RT_ARGUMENT,index_address RT_ARGUMENT,target RT_ARGUMENT){
	RT_Verify_Tape(address)
	RT_Verify_Tape(index_address)
	RT_Verify_Tape(target)

	for int(RT_Byte_to_int(RT_Get_value(index_address))) > len(RT_Get_value(address)) - 1{
		RT_Set_value(address, append(RT_Get_value(address),byte(0)))
	}
	index := RT_Byte_to_int(RT_Get_value(index_address))
	if index < 0 {RT_MakeError("index invalide")}
	data := RT_Get_value(address)[index]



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
    fmt.Fprintln(os.Stderr, "Erreur LG-SM :", error)
    os.Exit(1)
    return RT_Error{}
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
	if (b == 0){RT_MakeError("imposible de diviser par 0")}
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
		default:
			RT_MakeError("type inconpatible pour comparaison")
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
		default:
			RT_MakeError("type inconpatible pour comparaison")
		}
	}else {
    	RT_MakeError("Impossible de comparer deux types différents")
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
		default:
			RT_MakeError("type inconpatible pour comparaison")
		}
	}else {
    	RT_MakeError("Impossible de comparer deux types différents")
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
	RT_Set_value(addressB,RT_GET_CASE(addressA).Value)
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
	RT_Const_Scope.before_scope = append(RT_Const_Scope.before_scope, RT_Const_Scope.const_list)
	RT_Const_Scope.const_list = make(map[string]int)
}

func RT_LOCAL(address RT_ARGUMENT){//aloue une address et stoke la dans scope
	RT_ALLOUER(address)

	if !address.IsAddress{
		RT_MakeError("imposible de créer une variable dont l'addresse est une valeur immediate")
	}

	RT_LAST_ELEMENT_IN_SCOPE++
	RT_SCOPE[RT_LAST_ELEMENT_IN_SCOPE] = address.Address
}

func RT_POP_CONST_LIST(list *[]map[string]int) map[string]int {
    if len(*list) == 0 {
        panic("cannot POP an empty list")
    }
    last := (*list)[len(*list)-1]
    *list = (*list)[:len(*list)-1]
    return last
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
	RT_Const_Scope.const_list = RT_POP_CONST_LIST(&RT_Const_Scope.before_scope)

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
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_guillemet"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
}
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
}
RT_CONDITION_EGAL(RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_saut_ligne"),RT_GET_CONST("Q_test"))
if RT_test_SI(RT_GET_CONST("Q_test")){
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_slash"),RT_GET_CONST("Q_resultat"))
RT_copy(RT_GET_CONST("Q_lettre_n"),RT_GET_CONST("Q_octet"))
}
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_octet"),RT_GET_CONST("Q_resultat"))
RT_AJOUTER(RT_GET_CONST("Q_index"),RT_GET_CONST("Q_un"),RT_GET_CONST("Q_index"))
}
RT_FUSION_TEXT(RT_GET_CONST("Q_resultat"),RT_GET_CONST("Q_guillemet"),RT_GET_CONST("Q_resultat"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Q_resultat"))
RT_RETOUR()
return 1
}
func CSM_VERIFIER()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("TYPE"))
RT_Const_scope_maker("CIBLE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("CIBLE"))
RT_Const_scope_maker("CIBLE_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("CIBLE_TYPE"))
RT_Set_type(RT_Get_scope_const("CIBLE_TYPE"),1)
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TYPE"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("CIBLE"))
RT_OBTENIR_TYPE(RT_Get_scope_const("CIBLE"),RT_Get_scope_const("CIBLE_TYPE"))
RT_CONDITION_EGAL(RT_Get_scope_const("CIBLE_TYPE"),RT_Get_scope_const("TYPE"),RT_Get_scope_const("verificateur"))
if RT_test_SINON(RT_Get_scope_const("verificateur")){
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("MAUVAIS TYPE"))
RT_QUITTER(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_IMMEDIATE()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_Const_scope_maker("TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("TEXT"),4)
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Int_to_byte(255)")))
RT_Const_scope_maker("FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("FUSION"))
RT_Set_type(RT_Get_scope_const("FUSION"),4)
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("FUSION"),1)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_Convert(RT_Get_scope_const("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Int_to_byte(int64(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("))")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_String_to_byte(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("FUSION"),2)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_Set_type(RT_Get_scope_const("FUSION"),1)
RT_Convert(RT_Get_scope_const("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("[]byte{")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("}")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(3))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(3))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Const_scope_maker("M_temp", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_Get_scope_const("M_temp"))
RT_Set_type(RT_Get_scope_const("M_temp"),3)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("M_temp"))
if RT_test_SI(RT_Get_scope_const("M_temp")){
RT_Set_value(RT_Get_scope_const("FUSION"),RT_String_to_byte("true"))
}else{
RT_Set_value(RT_Get_scope_const("FUSION"),RT_String_to_byte("false"))
}
RT_LIBERATION(RT_Get_scope_const("M_temp"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Bool_to_byte(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_ADRESS()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("verification", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verification"))
RT_Set_type(RT_Get_scope_const("verification"),3)
RT_Const_scope_maker("TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("TEXT"),4)
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("0")))
RT_Const_scope_maker("FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("FUSION"))
RT_Set_type(RT_Get_scope_const("FUSION"),4)
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(7))),RT_Get_scope_const("verification"))
if RT_test_SI(RT_Get_scope_const("verification")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_GET_CONST(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))),RT_Get_scope_const("verification"))
if RT_test_SI(RT_Get_scope_const("verification")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("FUSION"),1)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_Convert(RT_Get_scope_const("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_MAKE_ADDRESS(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_Const_scope_maker("IMMEDIATE_TYPE", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("IMMEDIATE_TYPE"))
RT_Set_type(RT_Get_scope_const("IMMEDIATE_TYPE"),1)
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(10))),RT_Get_scope_const("verification"))
if RT_test_SI(RT_Get_scope_const("verification")){
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_OBTENIR_TYPE(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("IMMEDIATE_TYPE"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("IMMEDIATE_TYPE"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
CSM_IMMEDIATE()
RT_Convert(RT_Get_scope_const("IMMEDIATE_TYPE"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_MAKE_IMMEDIATE(")),RT_Get_scope_const("IMMEDIATE_TYPE"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_Get_scope_const("TEXT"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(11))),RT_Get_scope_const("verification"))
if RT_test_SI(RT_Get_scope_const("verification")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Get_scope_const(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_Mettre_second()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("argument_type", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("ARGUMENT_value", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_DEPILER_ARGUMENT(RT_Get_scope_const("argument_type"))
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_Const_scope_maker("TEXT", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("TEXT"),4)
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Int_to_byte(255)")))
RT_Const_scope_maker("FUSION", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("FUSION"))
RT_Set_type(RT_Get_scope_const("FUSION"),4)
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(5))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("FUSION"),1)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_Convert(RT_Get_scope_const("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Int_to_byte(int64(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("))")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(6))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_String_to_byte(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(8))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Set_type(RT_Get_scope_const("FUSION"),2)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("FUSION"))
RT_Set_type(RT_Get_scope_const("FUSION"),1)
RT_Convert(RT_Get_scope_const("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("[]byte{")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("}")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_CONDITION_EGAL(RT_Get_scope_const("argument_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(9))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_Get_scope_const("ARGUMENT_value"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(3))))
CSM_VERIFIER()
RT_DEPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
RT_Const_scope_maker("M_temp", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_Get_scope_const("M_temp"))
RT_Set_type(RT_Get_scope_const("M_temp"),3)
RT_copy(RT_Get_scope_const("ARGUMENT_value"),RT_Get_scope_const("M_temp"))
if RT_test_SI(RT_Get_scope_const("M_temp")){
RT_Set_value(RT_Get_scope_const("FUSION"),RT_String_to_byte("true"))
}else{
RT_Set_value(RT_Get_scope_const("FUSION"),RT_String_to_byte("false"))
}
RT_LIBERATION(RT_Get_scope_const("M_temp"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Bool_to_byte(")),RT_Get_scope_const("FUSION"),RT_Get_scope_const("TEXT"))
RT_FUSION_TEXT(RT_Get_scope_const("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")")),RT_Get_scope_const("TEXT"))
RT_EMPILER_ARGUMENT(RT_Get_scope_const("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_CONST()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_CONDITION_EGAL(RT_GET_CONST("Second_args_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Const_maker(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(", RT_PRO_ADDRESSE_LIBRE())\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}else{
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Const_maker(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(", ")),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_CONST_LOCAL()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_CONDITION_EGAL(RT_GET_CONST("Second_args_type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Const_scope_maker(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(", RT_PRO_ADDRESSE_LIBRE())\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}else{
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_QUOTE()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Const_scope_maker(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(", ")),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
RT_RETOUR()
return 1
}
func CSM_MEMSIZE()int{
RT_ENTRER_SCOPE()
RT_Const_scope_maker("verificateur", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("verificateur"))
RT_Set_type(RT_Get_scope_const("verificateur"),3)
RT_Const_scope_maker("ARGS_TYPE_VALEUR_ENTIER", RT_PRO_ADDRESSE_LIBRE())
RT_LOCAL(RT_Get_scope_const("ARGS_TYPE_VALEUR_ENTIER"))
RT_Set_type(RT_Get_scope_const("ARGS_TYPE_VALEUR_ENTIER"),1)
RT_Set_value(RT_Get_scope_const("ARGS_TYPE_VALEUR_ENTIER"),RT_Int_to_byte(int64(5)))
RT_CONDITION_EGAL(RT_GET_CONST("First_args_type"),RT_Get_scope_const("ARGS_TYPE_VALEUR_ENTIER"),RT_Get_scope_const("verificateur"))
if RT_test_SI(RT_Get_scope_const("verificateur")){
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Make_Mem(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
}
if RT_test_SINON(RT_Get_scope_const("verificateur")){
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("//TAILLE MEMOIRE DOIS AVOIRE UNE VALEUR ENTIERE\n")))
}
RT_RETOUR()
return 1
}
func CSM_TYPE()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Set_type(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_METTRE()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Set_value(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_Mettre_second()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_FONC()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("func CSM_")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("()int{\nRT_ENTRER_SCOPE()\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_EXECUTER()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("CSM_")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("()\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_SI()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("if RT_test_SI(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("){\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_SINON()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("if RT_test_SINON(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("){\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_CONVERTIRE()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_Convert(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_Set_type(RT_GET_CONST("FUSION"),1)
RT_copy(RT_GET_CONST("Second_args_value"),RT_GET_CONST("FUSION"))
RT_Convert(RT_GET_CONST("FUSION"),4)
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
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
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_POUR()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("switch RT_CleSwitch(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("){\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_CAS()int{
RT_ENTRER_SCOPE()
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("First_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("case RT_CleSwitch(")),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("):\n")),RT_GET_CONST("TEXT"))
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
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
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
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_GOFUNC()int{
RT_ENTRER_SCOPE()
RT_copy(RT_GET_CONST("First_args_value"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte("()\n")),RT_GET_CONST("TEXT"))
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
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Second_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Third_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(",")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Forths_args_type"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("Forths_args_value"))
CSM_ADRESS()
RT_DEPILER_ARGUMENT(RT_GET_CONST("FUSION"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_GET_CONST("FUSION"),RT_GET_CONST("TEXT"))
RT_FUSION_TEXT(RT_GET_CONST("TEXT"),RT_MAKE_IMMEDIATE(4,RT_String_to_byte(")\n")),RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_RETOUR()
return 1
}
func CSM_Transform()int{
RT_ENTRER_SCOPE()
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
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("error")))
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(1))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CONST()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(52))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CONST_LOCAL()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(33))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("func main(){\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(34))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("}")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(15))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_MEMSIZE()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(2))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_TYPE()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(3))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_METTRE()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(4))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Afficher("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(5))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_IMPRIMER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(16))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_FONC()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(17))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("RT_RETOUR()\nreturn 1\n}\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(23))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_EXECUTER()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(19))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_SI()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(20))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_SINON()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(21))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("}\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(31))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("for (true){\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(35))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("break;\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(36))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_copy("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(30))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CONVERTIRE()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(11))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_AJOUTER("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(12))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_SOUSTRAIRE("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(13))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_MULTIPLIER("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(14))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DIVISER_ENTIER("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(18))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_EGAL("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(7))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_INFERIEURE("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(6))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CONDITION_SUPERIEURE("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(8))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_ET("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(10))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_OU("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(9))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_BOOLEEN_NON("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(26))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EMPILER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(27))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DEPILER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(24))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EMPILER_ARGUMENT("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(25))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_DEPILER_ARGUMENT("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(28))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ALLOUER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(29))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIBERER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(22))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_CHARATER("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(37))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ENTRER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(38))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Set_List_Element("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(39))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_Get_List_Element("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(40))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_GOFUNC()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(42))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_EFFACER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(41))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIRE_FICHIER("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(43))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_ECRIRE_FICHIER("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(44))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_FUSION_TEXT("))
CSM_TROIS_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(45))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LONGEUR("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(46))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_PORTION_TEXT("))
CSM_QUATRE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(47))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LIBERATION("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(48))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_OBTENIR_TYPE("))
CSM_DEUX_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(49))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_QUITTER("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(50))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("}else{\n")))
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(51))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_Set_value(RT_GET_CONST("TEXT"),RT_String_to_byte("RT_LOCAL("))
CSM_UNE_OPERATION()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(32))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_POUR()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(53))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
CSM_CAS()
}
RT_CONDITION_EGAL(RT_GET_CONST("Instruction_Type"),RT_MAKE_IMMEDIATE(1,RT_Int_to_byte(int64(54))),RT_GET_CONST("Verificateur"))
if RT_test_SI(RT_GET_CONST("Verificateur")){
RT_DEPILER_ARGUMENT(RT_GET_CONST("TEXT"))
RT_EMPILER_ARGUMENT(RT_MAKE_IMMEDIATE(4,RT_String_to_byte("default:\n")))
}
RT_RETOUR()
return 1
}
