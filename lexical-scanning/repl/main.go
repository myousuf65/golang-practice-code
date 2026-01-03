package main

import (
	"bufio"
	"fmt"
	"os"
)




func main(){


	// var name string;
	// fmt.Println("what is your name ?")
	// fmt.Scan(&name)
	// fmt.Println("your name is: ", name)

	// fmt.Println("what is your name ? ")
	// name, _ := bufio.NewReader(os.Stdin).ReadString('\n')	
	// fmt.Println("your name is", name)

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan(){
		fmt.Println("scanning finished")
	}

	fmt.Println("SCANNED STUFF :: ")
	fmt.Println(scanner.Text())
	
}
