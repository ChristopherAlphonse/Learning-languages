package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	level := flag.String("level", "[INFO]", "Log level prefix")
	flag.Parse()

	f, err := os.Open("./log.text")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, *level) {
			fmt.Println(line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
