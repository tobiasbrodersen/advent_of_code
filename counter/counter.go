package counter

func IntCounter(i []int) map[int]int {
	m := make(map[int]int)
	for _, v := range i {
		mv, exist := m[v]
		if !exist {
			m[v] = 0
		}
		m[v] = mv + 1
	}
	return m
}

func StringCounter(i []string) map[string]int {
	m := make(map[string]int)
	for _, v := range i {
		mv, exist := m[v]
		if !exist {
			m[v] = 0
		}
		m[v] = mv + 1
	}
	return m
}
