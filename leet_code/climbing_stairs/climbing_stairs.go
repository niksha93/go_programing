package climbing_stairs

func WaytOClimb(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	if n == 2 {
		return 2
	}

	arr := make([]int, n)
	arr[0] = 1
	arr[1] = 2

	for i := 2; i < n; i++ {
		arr[i] = arr[i-1] + arr[i-2]
	}

	return arr[n-1]

}
