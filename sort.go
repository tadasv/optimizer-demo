package main

func Sort(input []string) []string {
	if len(input) <= 1 {
		return input
	}
	quick3way(input, 0, len(input)-1, 0)
	return input
}

func quick3way(a []string, lo, hi, d int) {
	if hi <= lo {
		return
	}

	lt, gt := lo, hi
	v := charAt(a[lo], d)
	i := lo + 1
	for i <= gt {
		t := charAt(a[i], d)
		if t < v {
			a[lt], a[i] = a[i], a[lt]
			lt++
			i++
		} else if t > v {
			a[i], a[gt] = a[gt], a[i]
			gt--
		} else {
			i++
		}
	}

	// a[lo..lt-1] < v = a[lt..gt] < a[gt+1..hi]
	quick3way(a, lo, lt-1, d)
	if v >= 0 {
		quick3way(a, lt, gt, d+1)
	}
	quick3way(a, gt+1, hi, d)
}

func charAt(s string, d int) int {
	if d < len(s) {
		return int(s[d])
	}
	return -1
}
