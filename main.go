package main

import "fmt"

func main(){
	var mile float64
	fmt.Println("masir chand mile ast?")
	fmt.Scanln(&mile)

	kilometer := mile * 1.60934
	fmt.Println("masir chand kilometr ast:", kilometer)


	var price int
	if kilometer <= 10 {
		price = 500000
	}else { price = 500000 + int(kilometer-10) * 350000}
	fmt.Println("hazine safar:",price)

	weater := "barani"
	if weater == "barani" {
		price = price * 2
		fmt.Println("hazine masir dar hava barani:", price,"toman")
	} else {
		fmt.Println("hazine masir dar hava khoshk:", price,"toman")
	}


}