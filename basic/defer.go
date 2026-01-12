package main

func endApp() {
	println("Application Ended.")
}

func startApp() {

	defer endApp()

	println("Application Started.")
	println("bla bla.")
	println("bla bla.")

}

func main() {
	startApp()
}
