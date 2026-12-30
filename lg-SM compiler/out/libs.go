package main

func INCREMENT(){
	a:= RT_POP(&RT_ARG_STACK)
	RT_ARG_STACK = append(RT_ARG_STACK,
		RT_MemCase{
			StorageType: TYPE_ENTIER,
			Value: RT_Int_to_byte(int64(RT_Byte_to_int(a.Value) + 1)),
		})
}

