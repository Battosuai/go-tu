package main

import "fmt"

func main(){
	t:= []byte("string")

	fmt.Println(len(t),t)
	fmt.Println(t[2])
	fmt.Println(t[:2])
	fmt.Println(t[2:])
	fmt.Println(t[3:5],len(t[3:5]))

	a := [3] int {1,2,3}
	fmt.Println(a, a[1])
	a[1] = 4
	fmt.Println(a, a[1])
	b := a
	b[1] = 6
	fmt.Println(a,b)

	c := [] int {1,2,3}
	c[1] = 5
	d := c
	d[0] = 6
	fmt.Println(c,d) 

	e := "Hello World"
	e += " not to you"
	fmt.Println(e,e[1])

	p := map [string] int {}

	n := p["the"]

	m, ok := p["and"]
	
	fmt.Println(n,m,ok)

	p["the"]++

	o, ok := p["the"]
	fmt.Println(o,ok)
}