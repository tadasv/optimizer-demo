package main

func Sort(input []string) []string {
	if len(input) <= 1 {
		return input
	}
	quick3way(input, 0, len(input)-1, 0)
	return input
}

func insertionSort(a []string, lo, hi, d int) {
	for i := lo; i <= hi; i++ {
		for j := i; j > lo && less(a[j], a[j-1], d); j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

func less(v, w string, d int) bool {
	for i := d; i < len(v) && i < len(w); i++ {
		if v[i] < w[i] {
			return true
		}
		if v[i] > w[i] {
			return false
		}
	}
	return len(v) < len(w)
}

func quick3way(a []string, lo, hi, d int) {
	if hi <= lo {
		return
	}

	// Skip common prefix
	for {
		c := charAt(a[lo], d)
		if c == -1 {
			return
		}
		match := true
		for i := lo + 1; i <= hi; i++ {
			if charAt(a[i], d) != c {
				match = false
				break
			}
		}
		if !match {
			break
		}
		d++
	}

	if hi-lo <= 15 {
		insertionSort(a, lo, hi, d)
		return
	}

	lt, gt := lo, hi
	mid := lo + (hi-lo)/2; a[lo], a[mid] = a[mid], a[lo]; v := charAt(a[lo], d)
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
