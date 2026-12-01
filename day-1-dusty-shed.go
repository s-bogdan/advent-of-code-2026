package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func day1() {
	fmt.Println("Puzzle 1: " + day1part1())
	fmt.Println("Puzzle 2: " + day1part2())
}
func day1part1() string {
	arr := make([]int, 1000)
	f, err := os.Open("day-1-dusty-shed.txt")
	if err != nil {
		log.Fatal("File reading error", err)
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		n, _ := strconv.Atoi(scanner.Text())
		arr[n]++
	}
	// m1>m2>m3
	var m1, m2, m3, i1, i2, i3 int
	for i, n := range arr {
		if n >= m1 {
			m3 = m2
			i3 = i2
			m2 = m1
			i2 = i1
			m1 = n
			i1 = i
		} else if n >= m2 {
			m3 = m2
			i3 = i2
			m2 = n
			i2 = i
		} else if n >= m3 {
			m3 = n
			i3 = i
		}

	}
	return strconv.Itoa(i1 * i2 * i3)
}

func day1part2() string {
	arr := make([]int, 1000)
	f, err := os.Open("day-1-dusty-shed.txt")
	if err != nil {
		log.Fatal("File reading error", err)
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		n, _ := strconv.Atoi(scanner.Text())
		arr[n]++
	}
	// 0<m1<m2<m3 (0 = no item)
	var m1, m2, m3, i1, i2, i3 int
	m1 = 1000
	m2 = 1000
	m3 = 1000
	for i, n := range arr {
		if n == 0 {
			continue
		} else {
			if n < m3 {
				if n < m2 {
					if n < m1 {
						m3 = m2
						i3 = i2
						m2 = m1
						i2 = i1
						m1 = n
						i1 = i
					} else {
						m3 = m2
						i3 = i2
						m2 = n
						i2 = i
					}
				} else {
					m3 = n
					i3 = i
				}
			}
		}
	}
	return strconv.Itoa(i1 * i2 * i3)
}
