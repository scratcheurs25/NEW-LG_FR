package main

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
type RT_CONST_SCOPE struct{
	const_list map[string]int
	before_scope []map[string]int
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
	return RT_MAKE_ADDRESS(RT_CONST_VAR[name])
}

func RT_Get_scope_const(name string) RT_ARGUMENT{
	return RT_MAKE_ADDRESS(RT_Const_Scope.const_list[name])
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


func main(){
RT_Make_Mem(1)
RT_Const_scope_maker("adresse", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_Get_scope_const("adresse"))
RT_Set_type(RT_Get_scope_const("adresse"),4)
RT_Set_value(RT_Get_scope_const("adresse"),RT_String_to_byte("hello world"))
RT_Afficher(RT_Get_scope_const("adresse"))
}