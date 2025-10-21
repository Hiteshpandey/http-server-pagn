package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func main() {
	fpath := "./text_newline.txt"
	fmt.Println("File scan starting for file: ", fpath)
	fmt.Println("========================================================================")
	file, err := os.Open(fpath)
	if err != nil {
		panic("File Open error: " + err.Error())
	}

	var currentLine string
	for {
		readBytes := make([]byte, 8)
		bytesRead, err := file.Read(readBytes)
		if err != nil {
			if err == io.EOF {
				break
			}
			panic("File read error: " + err.Error())
		}

		readBytes = readBytes[:bytesRead]
		if i := bytes.IndexByte(readBytes, '\n'); i != -1 {
			currentLine += string(readBytes[:i])
			fmt.Printf("read: %s", currentLine)
			currentLine = ""
			readBytes = readBytes[i+1:]
		}
		currentLine += string(readBytes)

	}

	if len(currentLine) > 0 {
		fmt.Printf("read: %s", currentLine)
	}
	fmt.Println("========================================================================")
	fmt.Println("File scan done for file: ", fpath)

}
