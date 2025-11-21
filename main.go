/*
author Ethan White
version 1.0.0
date 2025-11-21
fileoverview This program will ask for sweater colour and tell you if you should get it or not
 */

package main 

import (
	"fmt"
	"strings"
)

func main() {

	// constants
	const red string = "red"
	const white string = "white"
	const blue string = "blue"
	const black string = "black"

	// input
	var colour string
	fmt.Print("What colour sweater would you like: Red, White, Black or Blue? ")
	fmt.Scanln(&colour)

	// convert input to lowercase so comparisons still work
	colour = strings.ToLower(colour)

	// process
	if colour == red {
		fmt.Println("This colour will look good on you.\nHow about a pair of jeans to go with the sweater?")
	} else if colour == white || colour == black {
		fmt.Println("You have enough sweaters in this colour.")
	} else if colour == blue {
		fmt.Println("This colour doesn’t go well with your eyes.")
	} else {
		fmt.Println("Your colour choice is invalid.")
	}

	fmt.Println("\nDone.")
}
