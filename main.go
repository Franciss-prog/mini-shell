package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	// init scanner
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// for command input
		fmt.Print("$: ")

		// validate the input
		if !scanner.Scan() {
			fmt.Print("")
			break
		}

		// if they input something, trim it
		command := strings.TrimSpace(scanner.Text())

		// if the user entered and input nothing, give another line
		if command == "" {
			continue
		}

		// strip the args
		args := strings.Fields(command)

		// validate the args is 0
		if args[0] == "exit" {
			break
		}

		// execute the command of the  args
		execmd := exec.Command(args[0], args[1:]...)

		// connect to outputs three child components
		execmd.Stdin = os.Stdin
		execmd.Stdout = os.Stdout
		execmd.Stderr = os.Stderr

		// run it
		run := execmd.Run()

		// create a var for exec error
		var execErr *exec.Error

		// validate the result
		if errors.As(run, &execErr) {
			fmt.Println("command error: ", execErr)
			continue
		}
	}

}
