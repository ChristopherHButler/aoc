package main

import (
	"aoc/puzzles"
	"fmt"
	"time"
)

func main() {
	currentDate := time.Now().Format("02-01-2006")
	fmt.Printf("AoC: %s\n", currentDate)
	fmt.Println("-----------------")

	// test boilerplate
	// Note - Go does not suport default values or optional parameters.
	// testDate := "01-12-2000"
	// params: date, useTestData
	// puzzles.Boilerplate.SolvePart1(testDate, true)
	// puzzles.Boilerplate.SolvePart2(testDate, true)

	// run puzzle solvers
	// puzzles.Dec01.SolvePart1(currentDate, true) // ans: 1147
	puzzles.Dec01.SolvePart2("01-12-2025", false) // ans: 6789

	// puzzles.Dec02.SolvePart1(currentDate, true) // ans: 23039913998
	// puzzles.Dec02.SolvePart2(currentDate, true) // ans: 35950619148

	// puzzles.Dec03.SolvePart1("03-12-2025", true) // ans: 17321
	// puzzles.Dec03.SolvePart2("03-12-2025", true) // ans: 171989894144198

	// puzzles.Dec04.SolvePart1(currentDate, false) // ans: 1460
	// puzzles.Dec04.SolvePart2(currentDate, true) // ans: 9243

	// puzzles.Dec05.SolvePart1("05-12-2025", true) // ans: 694
	// puzzles.Dec05.SolvePart2("05-12-2025", true) // ans: 352716206375547

	// puzzles.Dec06.SolvePart1("06-12-2025", true) // ans: 8108520669952
	// puzzles.Dec06.SolvePart2("06-12-2025", true) // ans: 11708563470209

	// puzzles.Dec07.SolvePart1("07-12-2025", false) // ans:
	//puzzles.Dec07.SolvePart2("07-12-2025", false) // ans:
}
