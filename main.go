package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Guessing Game")
	fmt.Println("The random number will be ordered. Try to guess. The integer is between 0 and 100")

	x := rand.Int64N(101)
	scanner := bufio.NewScanner(os.Stdin)
	chutes := [10]int64{}

	for i := range chutes {
		fmt.Println("What is your guess?")
		scanner.Scan()
		chute := scanner.Text()
		chute = strings.TrimSpace(chute)

		chuteInt, err := strconv.ParseInt(chute, 10, 64)
		if err != nil {
			fmt.Println("Your guess to need be a integer!")
			return
		}

		switch {
		case chuteInt < x:
			fmt.Println("You made a mistake! The number ordered is over that", chuteInt)
		case chuteInt > x:
			fmt.Println("You made a mistake! The number ordered is under that", chuteInt)
		case chuteInt == x:
			fmt.Printf(
				"Congrats! You got it right! The number was: %d\n"+
					"You got it right in %d tries. \n"+
					"These were their attempts: %v\n",
				x, i+1, chutes[:i],
			)
			return
		}

		chutes[i] = chuteInt
	}

	fmt.Printf("Unfortunately you didn't get the number right. The number was: %d\n"+
		"You had 10 attempts. \n"+
		"These were their attempts: %v\n",
		x, chutes,
	)
}
