package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type problem struct {
	q string
	a int
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	
	fmt.Print("Enter number of problems: ")
	numInput, _ := reader.ReadString('\n')
	numInput = strings.TrimSpace(numInput)
	numProblems, _ := strconv.Atoi(numInput)

	
	problems := make([]problem, numProblems)

	for i := 0; i < numProblems; i++ {
		fmt.Printf("Enter problem %d (example: 70+22): ", i+1)
		qInput, _ := reader.ReadString('\n')
		qInput = strings.TrimSpace(qInput)

		
		parts := strings.Split(qInput, "+")
		if len(parts) != 2 {
			fmt.Println(" Invalid format! Use like 70+22")
			i--
			continue
		}
		n1, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		n2, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		answer := n1 + n2

		problems[i] = problem{q: qInput, a: answer}
	}

	
	correctAnswer := 0
	for i, p := range problems {
		fmt.Printf("Problem %d: %s = ", i+1, p.q)
		userAnsStr, _ := reader.ReadString('\n')
		userAnsStr = strings.TrimSpace(userAnsStr)
		userAns, _ := strconv.Atoi(userAnsStr)

		if userAns == p.a {
			correctAnswer++
		}
	}

	
	fmt.Printf("\nYour result is %d out of %d\n", correctAnswer, len(problems))
}
