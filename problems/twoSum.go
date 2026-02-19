package main

import "fmt"

    // vector<int> nums = {2, 7, 11, 15};
    // int target = 9;

func twoSum(xs []int, target int) {
	num_map := map[int]int{}
	for i, v := range xs {
		// fmt.Println(i, v)
		complement := target - v
		// fmt.Println(complement)
		// fmt.Println(num_map)
		
		if _, ok := num_map[complement]; ok {
			fmt.Println(num_map[complement], i)
			break;
		}
		num_map[v] = i
	}
}

func main() {
	xs := []int{3, 2, 4}
	target := 6
	twoSum(xs, target)
}