package main

import (
	"fmt"
	"io"
	"os"
)

func checkError(e error) {
	if e != nil {
		panic(e)
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer file.Close()
		defer close(out)

		var currentLine []byte
		var totalBytes int
		const bufferSize = 8
		buff := make([]byte, bufferSize)

		for {
			bytesRead, err := file.Read(buff[totalBytes:])

			if err == io.EOF {
				break
			}
			checkError(err)

			totalBytes += bytesRead

			var newlineFound bool
			for i := 0; i < totalBytes; i++ {
				if buff[i] == '\n' {
					currentLine = append(currentLine, buff[:i]...)
					out <- string(currentLine)
					currentLine = nil

					copy(buff, buff[i+1:totalBytes])

					totalBytes -= (i + 1)
					newlineFound = true
					break
				}
			}

			if !newlineFound {
				currentLine = append(currentLine, buff[:totalBytes]...)
				totalBytes = 0
			}
		}

		if len(currentLine) > 0 {
			out <- string(currentLine)
		}
	}()

	return out
}

func main() {
	file, err := os.Open("./messages.txt")
	checkError(err)

	lines := getLinesChannel(file)

	for line := range lines {
		fmt.Printf("read %s\n", line)
	}
}
