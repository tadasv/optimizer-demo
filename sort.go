package main

func Sort(input []string) []string {
	n := len(input)
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			if input[j] > input[j+1] {
				input[j], input[j+1] = input[j+1], input[j]
			}
		}
	}
	return input
}
