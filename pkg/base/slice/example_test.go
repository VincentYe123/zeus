package slice

import "fmt"

func ExampleStrSliceContains() {
	strSli := []string{"name", "age", "gender"}
	name := StrSliceContains(strSli, "name")
	fmt.Printf("%v\n", name)

	// OutPut:
	// true
}
