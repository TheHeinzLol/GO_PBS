package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func main () {
	//reader := bufio.NewReader(io.Reader)
	f, err := os.Open("poem.txt")
	if err != nil {
		log.Fatalf("error", "error", err)
	}
	lines := getLinesChannel(f)
	for line := range lines {
		fmt.Println(line)
	}
}

func getLinesChannel(f io.ReadCloser) <- chan string {
	out := make(chan string, 1)

	go func() {
		defer f.Close()
		defer close(out)


		var str string
		for {
			data := make([]byte, 8)
			_, err := f.Read(data)
			if err != nil {
				break
			}
			if i := bytes.IndexByte(data, '\n'); i > 0 {
				str += string(data[:i])
				data = data[i+1:]
				out <- str
				str = ""
			}
			str += string(data)
		}
		if len(str) != 0 {
			out <- str
		}
	}()

	return out
}
