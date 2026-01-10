package main

func Name() {
	println("Hello My Name is Mek")
}

func NameReturn() string {
	return "Mek"
}

func NameReturns() (string, string) {
	return "FirstName", "LastName"
}

func NameParam(name string) string {
	return name
}

func NameParams(name1 string, name2 string) string {
	return name1 + " " + name2
}

func NameReturnsParams(firstName string, lastName string) (string, string) {
	return firstName, lastName
}

func NameReturnsParamss(firstName string, midName string, lastName string, age int) (string, string, string, int) {
	return firstName, midName, lastName, age
}

// SumAll VARARGS (variable arguments)
func SumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {

	println(SumAll(10, 20, 420))

}
