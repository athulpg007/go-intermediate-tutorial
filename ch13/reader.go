package main

import (
	"fmt"
	"io"
	"os"
)

func countLetters(r io.Reader) (map[string]int, error) {
	buf := make([]byte, 2048)
	out := map[string]int{}

	for {
		n, err := r.Read(buf)
		for _, b := range buf[:n] {
			if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
				out[string(b)]++
			}
		}
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func main() {
	// text := "Hello, World!"
	// reader := strings.NewReader(text)
	// counts, err := countLetters(reader)

	file, err := os.Open("file.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	counts, err := countLetters(file)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for letter, count := range counts {
		fmt.Println(letter, count)
	}

}
