package main
import (
	"encoding/binary"
	"fmt"
	"strconv"
	"bufio"
	"os"
	"strings"
	"io"
)
// this is the lg-sm runtime
// lg-sm is compile to Golang
type RT_MemCase struct{
	storageType int8 
	value []byte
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
func RT_Set_type(address int, Type int8){
	RT_MEMORY_TAPE[address].storageType = Type
}// for an instruction like TYPE ENTIER @testVar
func RT_GetType(address int) int8{
	return  RT_MEMORY_TAPE[address].storageType
}
func RT_GET_CASE(address int) RT_MemCase{
	return RT_MEMORY_TAPE[address]
}
func RT_SET_CASE(address int, mem RT_MemCase){
	RT_MEMORY_TAPE[address] = mem
}
func RT_Set_value(address int, value []byte){
	RT_MEMORY_TAPE[address].value = value
}
func RT_Get_value(address int) []byte{
	return  RT_MEMORY_TAPE[address].value
}
func RT_Convert(address int, Type int8){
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
		intermedière := int64(binary.LittleEndian.Uint64(value))
		final = RT_String_to_byte(strconv.FormatInt(intermedière,10)) // this line covert int64 to string to byte
		RT_Set_type(address,TYPE_TEXT)
	case TYPE_BOOLEEN:
		final = RT_Bool_to_byte(RT_Byte_to_int(RT_Get_value(address)) != 0)
		RT_Set_type(address,TYPE_BOOLEEN)
	}
	return final
}
func RT_ENTRER(address int){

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
	a:= RT_Byte_to_string(RT_Get_value(Where))[RT_Byte_to_int(RT_Get_value(Which))] 
	RT_Set_type(Target,TYPE_CHARATER)
	RT_Set_value(Target, []byte{a})	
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
	fmt.Println(RT_Byte_to_string(RT_Get_value(address)))
}
func RT_Byte_to_int(value []byte) int64{
	return int64(binary.LittleEndian.Uint64(value))
}
func RT_AJOUTER(valeurA int, valeurB int, sortie int){
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a + b))
}
func RT_SOUSTRAIRE(valeurA int, valeurB int, sortie int){
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a - b))
}
func RT_MULTIPLIER(valeurA int, valeurB int, sortie int){
	a := RT_Byte_to_int(RT_Get_value(valeurA))
	b := RT_Byte_to_int(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Int_to_byte(a * b))
}
func RT_DIVISER_ENTIER(valeurA int, valeurB int, sortie int){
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
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a && b))
}
func RT_BOOLEEN_OU(valeurA int, valeurB int, sortie int){
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	b := RT_Byte_to_bool(RT_Get_value(valeurB))
	RT_Set_value(sortie,RT_Bool_to_byte(a || b))
}
func RT_BOOLEEN_NON(valeurA int,  sortie int){
	a := RT_Byte_to_bool(RT_Get_value(valeurA))
	RT_Set_value(sortie,RT_Bool_to_byte(!a))
}
func RT_CONDITION_EGAL(valeurA int , valeurB int, sortie int){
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
		}		
	}
}
func RT_CONDITION_SUPERIEURE(valeurA int , valeurB int, sortie int){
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
	if RT_GetType(valeurA) == RT_GetType(valeurB){
		switch RT_GetType(valeurA){
		case TYPE_ENTIER:
			a:= RT_Byte_to_int(RT_Get_value(valeurA))
			b:= RT_Byte_to_int(RT_Get_value(valeurB))
			RT_Set_value(sortie,RT_Bool_to_byte(a < b))
		}		
	}
}
func RT_IMPRIMER(valeur int){
	fmt.Print(RT_Byte_to_string(RT_Get_value(valeur)))
}
func RT_POP(list *[]RT_MemCase) RT_MemCase {
    if len(*list) == 0 {
        panic("cannot POP an empty list")
    }
    last := (*list)[len(*list)-1]
    *list = (*list)[:len(*list)-1]
    return last
}	
func RT_EMPILER_ARGUMENT(valeur int){
	a:= RT_GET_CASE(valeur)
	RT_ARG_STACK = append(RT_ARG_STACK, a)
}
func RT_DEPILER_ARGUMENT(valeur int){
	a:= RT_POP(&RT_ARG_STACK)
	RT_SET_CASE(valeur,a)	
}
func RT_EMPILER(valeur int){
	a:= RT_GET_CASE(valeur)
	RT_STACK = append(RT_STACK, a)
}
func RT_DEPILER(valeur int){
	a:= RT_POP(&RT_STACK)
	RT_SET_CASE(valeur,a)	
}
func RT_PRO_ADDRESSE_LIBRE() int {
    for i, v := range RT_Allouer {
        if !v {
            return i
        }
    }
    return -1 // Aucun élément false
}
func RT_copy(addressA int,addressB int){
	RT_Set_value(addressB,RT_Get_value(addressA))
}
func RT_ALLOUER(address int){
	RT_Allouer[address] = true
}
func RT_LIBERER(address int){
	RT_Allouer[address] = false
}
func RT_test_SI(valeur int)bool{
	return RT_Byte_to_bool(RT_Get_value(valeur))
} //coter runtime
func RT_test_SINON(valeur int)bool{
	return !RT_Byte_to_bool(RT_Get_value(valeur))
}
/* suppported instruction
	@const 
	TYPE
	METTRE
	AFFICHER
	AJOUTER
	SOUSTRAIRE
	MULTIPLIER
	DIVISER_ENTIER
	CONDITION_SUPERIEURE
	CONDITION_INFERIEURE
	BOOLEEN_ET
	BOOLEEN_NON
	BOOLEEN_OU
	CONDITION_EGAL
	MEMSIZE
	FONC //rien Coté runtime
	RETOUR //rien Coté runtime
	EXECUTER//rien coter runTime
	SI*
	SINON*
	FIN*
	CARATERE v var result
	IMPRIMER
	EMPILER_ARGUMENT
	DEPILER_ARGUMENT
	EMPILER
	DEPILER
	ALLOUER
	LIBERER
	PRO_ADDRESSE_LIBRE
	REPETER
	SAUT 
	FIN_REPETITION
	unsuported 
	DECIMALE Type
	DIVISER_FLOTANT
	MULTIPLIER_FLOTANT
	pas tout a fais fini
	CONVERTIRE
*/


func CSM_ENTRER()int{
RT_Const_maker("inter", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("inter"))
RT_Set_type(RT_GET_CONST("inter"),4)
RT_ENTRER(RT_GET_CONST("inter"))
RT_Convert(RT_GET_CONST("inter"),1)
RT_EMPILER(RT_GET_CONST("inter"))
RT_Set_value(RT_GET_CONST("inter"),RT_Int_to_byte(int64(0)))
RT_LIBERER(RT_GET_CONST("inter"))
return 1
}
func main(){
RT_Make_Mem(100)
RT_Const_maker("entrer1", 0)
RT_Set_type(RT_GET_CONST("entrer1"),1)
RT_Const_maker("entrer2", 1)
RT_Set_type(RT_GET_CONST("entrer2"),1)
RT_ALLOUER(RT_GET_CONST("entrer1"))
RT_ALLOUER(RT_GET_CONST("entrer2"))
CSM_ENTRER()
RT_DEPILER(RT_GET_CONST("entrer1"))
CSM_ENTRER()
RT_DEPILER(RT_GET_CONST("entrer2"))
RT_Const_maker("index", 2)
RT_ALLOUER(RT_GET_CONST("index"))
RT_Set_type(RT_GET_CONST("index"),1)
RT_Const_maker("result", 3)
RT_ALLOUER(RT_GET_CONST("result"))
RT_Set_type(RT_GET_CONST("result"),1)
RT_Set_value(RT_GET_CONST("result"),RT_Int_to_byte(int64(1)))
for (true){
RT_Const_maker("un", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("un"))
RT_Set_type(RT_GET_CONST("un"),1)
RT_Set_value(RT_GET_CONST("un"),RT_Int_to_byte(int64(1)))
RT_MULTIPLIER(RT_GET_CONST("result"),RT_GET_CONST("entrer1"),RT_GET_CONST("result"))
RT_AJOUTER(RT_GET_CONST("index"),RT_GET_CONST("un"),RT_GET_CONST("index"))
RT_LIBERER(RT_GET_CONST("un"))
RT_Const_maker("egal", RT_PRO_ADDRESSE_LIBRE())
RT_ALLOUER(RT_GET_CONST("egal"))
RT_Set_type(RT_GET_CONST("egal"),3)
RT_Set_value(RT_GET_CONST("egal"),RT_Bool_to_byte(false))
RT_CONDITION_EGAL(RT_GET_CONST("index"),RT_GET_CONST("entrer2"),RT_GET_CONST("egal"))
if RT_test_SI(RT_GET_CONST("egal")){
RT_LIBERER(RT_GET_CONST("egal"))
break;
}
RT_LIBERER(RT_GET_CONST("egal"))
}
RT_Convert(RT_GET_CONST("result"),4)
RT_Afficher(RT_GET_CONST("result"))
}