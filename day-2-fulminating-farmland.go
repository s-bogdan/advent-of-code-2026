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
	//roygbv
	items := []string{"r", "o", "y", "g", "b", "v"}
	r := ring.New(len(items))
	for _, item := range items {
		r.Value = item
		r = r.Next()
	}
	distance := func(a, b string) int {
		for {
			if r.Value != a {
				r = r.Next()
			} else {
				break
			}
		}
		d := 0
		for {
			if r.Value != b {
				r = r.Next()
				d++
			} else {
				break
			}
		}
		return d
	}

	b, err := os.ReadFile("day-2-fulminating-farmland.txt")
	if err != nil {
		log.Fatal(err)
	}
	w := string(b)
	m := make(map[string]int)
	for i := 0; i < len(w); i++ {
		m[string(w[i])]++
	}
	sum := 0
	sum += m["r"] * 6
	last := "r"
	for i := len(items) - 1; i > 0; i-- {
		if val, ok := m[items[i]]; ok {
			sum += distance(last, items[i])
			sum += (val - 1) * 6
			last = items[i]
		}
	}
	return strconv.Itoa(sum)
}
