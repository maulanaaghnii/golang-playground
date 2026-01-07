package basic

import "fmt"

func NonDecimals() {

	var number1 uint8 = 255                   // 0 255
	var number2 uint16 = 65535                // 0 6535
	var number3 uint32 = 4294967295           // 0 4294967295
	var number4 uint64 = 18446744073709551615 //0 18446744073709551615
	var number5 int = 1234                    // like uint32 or uint64
	var number6 byte = 255                    //like uint8
	var number7 int8 = -43                    // -128 127
	var number8 int16 = 32767                 // -32768 32767
	var number9 int32 = 2147483647            // -2147483648 2147483647
	var number10 int64 = 9223372036854775807  // -9223372036854775808 9223372036854775807
	var number11 int = 1234                   // like int32 or int64
	var number12 rune = 1234                  // like int32

	fmt.Println(number1)
	fmt.Println(number2)
	fmt.Println(number3)
	fmt.Println(number4)
	fmt.Println(number5)
	fmt.Println(number6)
	fmt.Println(number7)
	fmt.Println(number8)
	fmt.Println(number9)
	fmt.Println(number10)
	fmt.Println(number11)
	fmt.Println(number12)

	fmt.Printf("nondecimal: %d\n", number11)

}

func Decimals() {
	var number13 float32 = 0.1756  //32-bit (4 byte) ~ 6–7 digit
	var number14 float64 = 132.432 //64-bit (8 byte) ~15–16 digit
	fmt.Println(number13)
	fmt.Println(number14)

	fmt.Printf("%T\n", number13)
	fmt.Printf("%T\n", number14)

	fmt.Printf("bilangan decimal: %f\n", number13)
	fmt.Printf("bilangan decimal: %.3f\n", number13)
	fmt.Printf("bilangan decimal: %.19f\n", number13)

	fmt.Printf("bilangan decimal: %f\n", number14)
	fmt.Printf("bilangan decimal: %.3f\n", number14)
	fmt.Printf("bilangan decimal: %.20f\n", number14)
}

func Bools() {
	var exist bool = true
	fmt.Printf("exist? %t \n", exist)
}
