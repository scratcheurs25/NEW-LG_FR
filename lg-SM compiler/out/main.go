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
)
func RT_Make_Mem(size int16){
	RT_Allouer = make([]bool, size)
	RT_MEMORY_TAPE = make([]RT_MemCase, size)
}
func RT_Const_maker(name string,value int){
    RT_CONST_VAR[name] = value
}

func RT_GET_CONST(name string)  int{
	return RT_CONST_VAR[name]
}
func RT_Verify_Tape(address int ){
		if len(RT_MEMORY_TAPE) < address - 1 {
		RT_MakeError("essaie d'acceder a une partie pas dans la memoire deinis")
	}
}

func RT_Set_type(address int, Type int8){
	RT_Verify_Tape(address)
	RT_MEMORY_TAPE[address].StorageType = Type
}// for an instruction like TYPE ENTIER @testVar
func RT_GetType(address int) int8{

	return  RT_MEMORY_TAPE[address].StorageType
}
func RT_GET_CASE(address int) RT_MemCase{
	RT_Verify_Tape(address)
	return RT_MEMORY_TAPE[address]
}
func RT_SET_CASE(address int, mem RT_MemCase){
	RT_Verify_Tape(address)
	RT_MEMORY_TAPE[address] = mem
}
func RT_Set_value(address int, value []byte){
	RT_Verify_Tape(address)
	RT_MEMORY_TAPE[address].Value = value
}
func RT_Get_value(address int) []byte{
	RT_Verify_Tape(address)
	return  RT_MEMORY_TAPE[address].Value
}
func RT_Convert(address int, Type int8){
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
func RT_Convert_from_CARATERE(address int,Type int8) []byte {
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
func RT_Convert_from_TEXT(address int,Type int8) []byte {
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
func RT_Convert_from_BOOLEEN(address int,Type int8) []byte {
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
func RT_Convert_from_ENTIER(address int,Type int8) []byte {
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

func RT_EFFACER(address int){
	RT_Verify_Tape(address)

	RT_Set_value(address, []byte{})
}

func RT_LIRE_FICHIER(address int, target int){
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

func RT_ECRIRE_FICHIER(address int, target int){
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
func RT_FUSION_TEXT(addressA int, addressB int , target int){

	RT_Verify_Tape(addressA)
	RT_Verify_Tape(addressB)
	RT_Verify_Tape(target)

	if !(RT_GetType(addressA) == TYPE_TEXT && RT_GetType(addressB) == TYPE_TEXT && RT_GetType(target) == TYPE_TEXT){
		RT_MakeError("FUSIONER utilise trois addresse TYPE text")
	}
	text := RT_Byte_to_string(RT_Get_value(addressA)) + RT_Byte_to_string(RT_Get_value(addressB))
	RT_Set_value(target, RT_String_to_byte(text))
}

func RT_ENTRER(address int){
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

func RT_CHARATER(Which int , Where int , Target int){
	RT_Verify_Tape(Which)
	RT_Verify_Tape(Where)
	RT_Verify_Tape(Target)
	a:= RT_Byte_to_string(RT_Get_value(Where))[RT_Byte_to_int(RT_Get_value(Which))]
	RT_Set_type(Target,TYPE_CHARATER)
	RT_Set_value(Target, []byte{a})
}

func RT_LONGEUR(address int,target int){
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

func RT_PORTION_TEXT(address int, debut_index_address int , fin_index_address int , target int){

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

func RT_Set_List_Element(address int,index_address int,value_address int){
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
func RT_Get_List_Element(address int,index_address int,target int){
	RT_Verify_Tape(address)
	RT_Verify_Tape(index_address)
	RT_Verify_Tape(target)

	data := RT_Get_value(address)[RT_Byte_to_int(RT_Get_value(index_address))]

	RT_Set_value(target, []byte{data})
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
func RT_Afficher(address int){//basic print fonc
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
func RT_AJOUTER(valeurA int, valeurB int, sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a + b))
}
func RT_SOUSTRAIRE(valeurA int, valeurB int, sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a - b))
}
func RT_MULTIPLIER(valeurA int, valeurB int, sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a * b))
}
func RT_DIVISER_ENTIER(valeurA int, valeurB int, sortie int){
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
func RT_BOOLEEN_ET(valeurA int, valeurB int, sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a && b))
}
func RT_BOOLEEN_OU(valeurA int, valeurB int, sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(valeurB)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a || b))
}
func RT_BOOLEEN_NON(valeurA int,  sortie int){
	RT_Verify_Tape(valeurA)
	RT_Verify_Tape(sortie)
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	RT_Set_value(sortie,RT_Bool_to_byte(!a))
}
func RT_CONDITION_EGAL(valeurA int , valeurB int, sortie int){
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
func RT_CONDITION_SUPERIEURE(valeurA int , valeurB int, sortie int){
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
func RT_CONDITION_INFERIEURE(valeurA int , valeurB int, sortie int){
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
func RT_IMPRIMER(address int){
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
func RT_EMPILER_ARGUMENT(address int){
	RT_Verify_Tape(address)
	a:= RT_GET_CASE(address)
	RT_ARG_STACK = append(RT_ARG_STACK, a)
}
func RT_DEPILER_ARGUMENT(address int){
	RT_Verify_Tape(address)
	a:= RT_POP(&RT_ARG_STACK)
	RT_SET_CASE(address,a)
}
func RT_EMPILER(address int){
	RT_Verify_Tape(address)
	a:= RT_GET_CASE(address)
	RT_STACK = append(RT_STACK, a)
}
func RT_DEPILER(address int){
	RT_Verify_Tape(address)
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
func RT_copy(addressA int,addressB int){
	RT_Verify_Tape(addressA)
	RT_Verify_Tape(addressB)
	RT_Set_value(addressB,RT_Get_value(addressA))
}

func RT_LIBERATION(address int){ //libere et reinitialise la case
	RT_Verify_Tape(address)

	RT_LIBERER(address)
	RT_Set_type(address, TYPE_NULL)
	RT_EFFACER(address)
}

func RT_ALLOUER(address int){
	RT_Verify_Tape(address)
	RT_Allouer[address] = true
}
func RT_LIBERER(address int){
	RT_Verify_Tape(address)
	RT_Allouer[address] = false
}
func RT_test_SI(address int)bool{
	RT_Verify_Tape(address)
	return RT_Byte_to_bool(RT_Get_value(address))
} //coter runtime
func RT_test_SINON(address int)bool{
	RT_Verify_Tape(address)
	return !RT_Byte_to_bool(RT_Get_value(address))
}



func main(){
RT_Make_Mem(1024)
RT_Const_maker("a", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("a"))
RT_Set_type(RT_GET_CONST("a"),4)
RT_Set_value(RT_GET_CONST("a"),RT_String_to_byte("out/test.txt"))
RT_Const_maker("text", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("text"))
RT_Set_type(RT_GET_CONST("text"),4)
RT_LIRE_FICHIER(RT_GET_CONST("a"),RT_GET_CONST("text"))
RT_Afficher(RT_GET_CONST("text"))
RT_Const_maker("b", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("b"))
RT_Set_type(RT_GET_CONST("b"),4)
RT_Const_maker("19", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("19"))
RT_Const_maker("30", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("30"))
RT_Set_type(RT_GET_CONST("19"),1)
RT_Set_type(RT_GET_CONST("30"),1)
RT_Set_value(RT_GET_CONST("19"),RT_Int_to_byte(int64(19)))
RT_Set_value(RT_GET_CONST("30"),RT_Int_to_byte(int64(30)))
RT_PORTION_TEXT(RT_GET_CONST("text"),RT_GET_CONST("19"),RT_GET_CONST("30"),RT_GET_CONST("b"))
RT_Afficher(RT_GET_CONST("b"))
RT_Set_type(RT_GET_CONST("19"),0)
RT_Set_type(RT_GET_CONST("30"),0)
RT_Set_type(RT_GET_CONST("a"),0)
RT_Set_type(RT_GET_CONST("text"),0)
RT_Set_type(RT_GET_CONST("b"),0)
RT_EFFACER(RT_GET_CONST("a"))
RT_EFFACER(RT_GET_CONST("text"))
RT_EFFACER(RT_GET_CONST("b"))
RT_EFFACER(RT_GET_CONST("19"))
RT_EFFACER(RT_GET_CONST("30"))
RT_LIBERER(RT_GET_CONST("a"))
RT_LIBERER(RT_GET_CONST("text"))
RT_LIBERER(RT_GET_CONST("b"))
}