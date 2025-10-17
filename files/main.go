package main

import (
	"fmt"
	"os"
)

func main() {
	FILENAME := []string{
		"Test1.txt",
		"Test2.txt",
		"Test3.txt",
	}

	ch := make(chan string, len(FILENAME))

	for _, file := range FILENAME {
		go getFile(file, ch)
	}

	for i := 0; i < len(FILENAME); i++ {
		fmt.Println(<-ch)
	}

}

func getFile(file string, ch chan string) {
	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		panic(err)
	}
	fmt.Printf("Content '%s' imported\n", file)
	ch <- string(content)
}
