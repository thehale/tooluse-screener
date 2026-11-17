// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"io"
)

func (o options) dispatch(arguments []string, in io.Reader, out, complaints io.Writer) int {
	subcommand, tail := firstAndRest(arguments)
	switch {
	case subcommand == "" && *o.answering:
		return o.complainOfHookOutsideCheck(complaints)
	case subcommand == "":
		o.printUsage(out)
		return 0
	case subcommand == "check":
		return o.runCheck(tail, in, out, complaints)
	case subcommand == "test":
		return o.runTests(tail, out, complaints)
	case subcommand == "version":
		return printVersion(out)
	default:
		return o.complainOfUnknownSubcommand(subcommand, complaints)
	}
}

func firstAndRest(arguments []string) (string, []string) {
	if len(arguments) == 0 {
		return "", nil
	} else {
		return arguments[0], arguments[1:]
	}
}

func (o options) complainOfUnknownSubcommand(subcommand string, complaints io.Writer) int {
	return o.complainOfUsage(complaints, "%q is not a subcommand. Use: %s check '%s'", subcommand, name, subcommand)
}

func (o options) complainOfHookOutsideCheck(complaints io.Writer) int {
	return o.complainOfUsage(complaints, "use %s check --hook", name)
}
