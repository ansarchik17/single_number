package main

import "fmt"

func singleNumber(nums []int) int {
	_map := make(map[int]bool)

	for _, num := range nums {
		if _, exists := _map[num]; exists {
			delete(_map, num)
		} else {
			_map[num] = true
		}
	}
	for key := range _map {
		return key
	}
	return -1
}

func main() {
	fmt.Println(singleNumber([]int{2, 2, 1}))
	fmt.Println(singleNumber([]int{4, 1, 2, 1, 2}))
}
