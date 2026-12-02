package main

import (
	"container/ring"
	"fmt"
	"log"
	"os"
	"strconv"
)

func day2() {
	fmt.Println("Puzzle 1: " + day2part1())
	fmt.Println("Puzzle 2: " + day2part2())
}

func day2part1() string {
	//roygbv
	items := []string{"r", "o", "y", "g", "b", "v"}
	r := ring.New(len(items))
	for _, item := range items {
		r.Value = item
		r = r.Next()
	}

	b, err := os.ReadFile("day-2-fulminating-farmland.txt")
	if err != nil {
		log.Fatal(err)
	}
	w := string(b)
	sum := 0
	dist := 0
	for i := 0; i < len(w); i++ {
		s := string(w[i])
		for {
			if s != r.Value.(string) {
				r = r.Next()
				dist++
			} else {
				sum += dist
				dist = 0
				r = r.Next()
				dist++
				break
			}
		}
	}
	return strconv.Itoa(sum)
}

func day2part2() string {
	return ""
}
