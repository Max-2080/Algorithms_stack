package main

import "fmt"

type Stack struct {
	Stack []int
}

func (j *Stack) Pop() {
	if len(j.Stack) == 0 {
		return
	} else {
		j.Stack = j.Stack[:len(j.Stack)-1]
	}
}

func (j *Stack) Push(data int) {
	j.Stack = append(j.Stack, data)
}

func (j *Stack) Seek() {
	if len(j.Stack) == 0 {
		fmt.Println(0)
		return
	} else {
		element := j.Stack[len(j.Stack)-1:]
		fmt.Println(element[0])
		return
	}
}

func (j *Stack) Size() {
	fmt.Println(len(j.Stack))
	return
}

func main() {
	var stek Stack
	stek.Push(7)
	stek.Push(0)
	stek.Push(9)
	stek.Push(1)
	stek.Push(15)
	stek.Seek()
	stek.Pop()
	stek.Size()
	stek.Seek()
	//stek.Pop()
	//stek.Seek()
	//stek.Pop()
	//stek.Seek()
	//stek.Pop()
}
