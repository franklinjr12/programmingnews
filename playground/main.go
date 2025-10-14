package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	m := make(map[string]string)
	m["a"] = "text1"
	m["b"] = "text2"
	b, err := json.Marshal(m)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(b))
}
