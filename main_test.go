package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"d/f":     "f\n",
		"d/.h":    "h\n",
		"d/sub/g": "g\n",
	}, []clitest.Case{
		{Args: []string{"a/b.c", ".c"}, Stdin: stdin, Stdout: "b\n"},
		{Args: []string{"a/b.c"}, Stdin: stdin, Stdout: "b.c\n"},
		{Args: []string{"-a", "a/b", "c/d"}, Stdin: stdin, Stdout: "b\nd\n"},
		{Args: []string{"-s", ".c", "a.c", "b.c"}, Stdin: stdin, Stdout: "a\nb\n"},
		{Args: []string{"a", "b", "c"}, Stdin: stdin, Stderr: "extra operand: c", Status: 1},
		{Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
