package counter

func IntCounter(i []int) map[int]int {
	c := make(map[int]int)
	for _, v := range i {
		mv, exist := c[v]
		if !exist {
			c[v] = 0
		}
		c[v] = mv + 1
	}
	return c
}
