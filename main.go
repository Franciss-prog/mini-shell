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

	// clear the terminal when i run go run .
	fmt.Print("\033[H\033[2J")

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

		// strip the args into strings
		args := strings.Fields(command)

		// if the 1st args is exit
		if args[0] == "exit" {
			break
		}

		// if the 1st args cd
		if args[0] == "cd" {
			path := ""

			// validate the len of args
			if len(args) >= 2 {
				path = args[1]
				continue
			} else {
				// if onlyu one args, bring the cd to home dir
				home, err := os.UserHomeDir()

				if err != nil {
					// give error message
					fmt.Println("cd: ", err)
					break
				}
				path = home
			}

			// run the chdir afvter verifiyoig the args inputed
			if err := os.Chdir(path); err != nil {
				fmt.Print("cd", err)
			}
			continue
		}

		// execute the command of the  args
		execmd := exec.Command(args[0], args[1:]...)

		// connect to outputs three child components
		execmd.Stdin = os.Stdin
		execmd.Stdout = os.Stdout
		execmd.Stderr = os.Stderr

		// run it
		run := execmd.Run()

		// print specific error
		if run != nil {
			// create a var for exec error
			var execErr *exec.ExitError

			// validate the result
			if errors.As(run, &execErr) {
				fmt.Println("command error: ", execErr.ExitCode())
				continue
			}

			// print the command error
			fmt.Println("command error: ", run)
		}

	}

}
