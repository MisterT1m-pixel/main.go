package main
import "fmt"
func main() {
	a := []int{5, 1, 2, 5}
    b := []int{4, 2, 5, 1, 1, 2}
mapA := make(map[int]bool)
mapB := make(map[int]bool)
for _, v := range a {
	mapA[v] = true
}
for _, v := range b {
	mapB[v] = true
}
var unique []int
var intersect []int
for v:=range mapA {unique = append (unique, v) 
}
for v :=range mapB {if mapA [v] {intersect = append(intersect v)}
}
fmt.Println(unique)
fmt.Println(intersect)
}