/**
 * @author Ethan White
 * @version 1.0.0
 * @date 2025-11-21
 * @fileoverview This program will ask for sweater colour and tell you if you should get it or not
 */

//assign constants
const red: string="red"
const white: string = "white"
const blue: string = "blue"
const black: string = "black"

//INPUT
let colour = prompt("What colour sweather would you like: Red,White,Black or Blue?")
 //Process
if (colour == red) {
  console.log("This colour will look good on you.\nHow about a pair of jeans to go with the sweater?")
}
else if (colour == white || colour == black) {
  console.log("You have enough sweaters in this colour.")
}
else if (colour == blue) {
  console.log("This colour doesn’t go well with your eyes.")
}

else {
  console.log("Your colour choice is invalid.")
}

console.log("\nDone.")