// Command props helps the scenes of tests/session: it makes files to look at, waits and weighs.
//
//	props files FOLDER PICTURES   papers, a plan and an archive in the one directory, four pictures in the other
//	props settle                  waits until the programs of this session have nothing to do, 60 s at most
//	props memory                  memory of every program of this session, as proportional set size
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 3 && args[0] == "files":
		err = files(args[1], args[2])
	case len(args) == 1 && args[0] == "settle":
		err = settle(time.Second, time.Minute)
	case len(args) == 1 && args[0] == "memory":
		err = memory(os.Stdout)
	default:
		fmt.Fprintln(os.Stderr, "usage: props files FOLDER PICTURES | props settle | props memory")
		os.Exit(64)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "props:", err)
		os.Exit(1)
	}
}
