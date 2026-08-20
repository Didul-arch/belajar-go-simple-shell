package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func execInput(input string) error {
	input = strings.TrimSuffix(input, "\n")
	args := strings.Split(input, " ")
	
	cmd := exec.Command(args[0], args[1:]...)

	switch args[0] {
		case "cd":
			// 'cd' to home dir with empty path not yet supported.
			if len(args) < 2 {
				return  errors.New("path required")
			}
			// Change the directory and return the error.
			return os.Chdir(args[1])
		case "exit":
			os.Exit(0)
	}

	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	return cmd.Run()
}

func main() {
	// TODO: Uncomment the code below to pass the first stage

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")
		command, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "error jing: ")
		}
		
		if err := execInput(command); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}
