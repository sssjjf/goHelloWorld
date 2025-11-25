package calc

func Add(a, b int) int {
	return a + b
}

func Sub(a, b int) int {
	return a - b
}

func Plus(a, b int) int {
	return a + b
}

func Test(a, b int) int {
    while a > 0 {
        a = a+b
    }
	return a + b
}
