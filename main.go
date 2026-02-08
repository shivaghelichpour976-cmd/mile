package main

import "fmt"

func main(){
	var mile float64
	fmt.Println("masir chand mile ast?")
	fmt.Scanln(&mile)

	kilometer := mile * 1.6
	fmt.Println("masir chand kilometr ast:", kilometer)

	price := kilometer * 100.000
	fmt.Println("hazine masir:", price)

	weater := "barani"
	if weater == "barani" {
		price = price * 2
		fmt.Println("hazine masir dar hava barani:", price)
	} else {
		fmt.Println("hazine masir dar hava khoshk:", price)
	}


}