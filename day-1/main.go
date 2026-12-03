package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

const INPUT_PATH = "input.txt"

func main() {
	var inventoryIds = load_input()

	var alreadyCheck []int = []int{}
	for range 3 {
		mostCommont := most_commont_num(inventoryIds, alreadyCheck)

		alreadyCheck = append(alreadyCheck, mostCommont)
	}

	var result int = 1

	for _, value := range alreadyCheck {
		result *= value
	}

	fmt.Printf("Multiplying these most commont IDs together gives %d\n", result)

	alreadyCheck = []int{}
	for range 3 {
		less_commont := less_commont_num(inventoryIds, alreadyCheck)
		alreadyCheck = append(alreadyCheck, less_commont)
	}

	result = 1
	for _, value := range alreadyCheck {
		result *= value
	}

	fmt.Printf("Multiplying these less commont IDs together gives %d\n", result)
}

func most_commont_num(nums []int, exclude []int) int {
	var mostCommontID int = nums[0]
	var lastMostCommontCount int = 1
	for i := range nums {
		currentID := nums[i]

		if slices.Contains(exclude, currentID) {
			continue
		}

		count := 0
		for j := range nums {
			if nums[j] == currentID {
				count++
			}
		}

		if count > lastMostCommontCount {
			mostCommontID = currentID
			lastMostCommontCount = count
		}
	}

	fmt.Printf("Most Commont id %d with %d\n", mostCommontID, lastMostCommontCount)
	return mostCommontID
}

func less_commont_num(nums []int, exclude []int) int {
	var lestCommontID int = nums[0]
	var lastlestCommontCount int = 1

	for i := range nums {
		currentID := nums[i]

		if slices.Contains(exclude, currentID) {
			continue
		}

		count := 0
		for j := range nums {
			if nums[j] != currentID {
				count++
			}
		}

		if count > lastlestCommontCount {
			lestCommontID = currentID
			lastlestCommontCount = count
		}
	}

	fmt.Printf("Less Commont id %d with %d\n", lestCommontID, len(nums)-lastlestCommontCount)
	return lestCommontID
}

// Util
func load_input() []int {
	var nums = []int{}
	fileHandle, err := os.Open(INPUT_PATH)
	if err != nil {
		panic(err)
	}

	defer fileHandle.Close()

	scanner := bufio.NewReader(fileHandle)

	for {
		line, err := scanner.ReadString('\n')

		if err == io.EOF {
			break
		}

		if err != nil {
			panic(err)
		}
		num, err := strconv.Atoi(strings.Trim(line, "\n"))

		if err != nil {
			panic(err)
		}

		nums = append(nums, num)
	}
	return nums
}
