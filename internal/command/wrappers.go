// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package command

import (
	"slices"
	"strings"

	"github.com/thehale/tooluse-screener/internal/git"
	"github.com/thehale/tooluse-screener/internal/shell"
)

func (c Command) Unwrapped() (Command, bool) {
	assignments, words := withoutWrappers(strings.Fields(c.Text))
	text := strings.Join(slices.Concat(assignments, words), " ")
	return Command{Text: text, Moved: c.Moved, Git: git.Read(text)}, text != c.Text
}

func withoutWrappers(words []string) (assignments, rest []string) {
	assignments = shell.Assignments(strings.Join(words, " "))
	rest = words[len(assignments):]
	if width := wrapperWidth(rest); width > 0 {
		innerAssignments, inner := withoutWrappers(rest[width:])
		return slices.Concat(assignments, innerAssignments), inner
	} else {
		return assignments, rest
	}
}

func wrapperWidth(words []string) int {
	if len(words) == 0 {
		return 0
	} else if one, isWrapper := wrappers[words[0]]; isWrapper {
		return one.width(words)
	} else {
		return 0
	}
}

type wrapper struct {
	valuedOptions []string
	operands      int
	lookups       []string
}

var wrappers = map[string]wrapper{
	"builtin": {},
	"command": {lookups: []string{"-v", "-V"}},
	"env":     {valuedOptions: []string{"-u", "--unset", "-C", "--chdir", "-S", "--split-string"}},
	"exec":    {valuedOptions: []string{"-a"}},
	"ionice":  {valuedOptions: []string{"-c", "--class", "-n", "--classdata"}},
	"nice":    {valuedOptions: []string{"-n", "--adjustment"}},
	"nohup":   {},
	"setsid":  {},
	"stdbuf":  {valuedOptions: []string{"-i", "--input", "-o", "--output", "-e", "--error"}},
	"sudo": {valuedOptions: []string{
		"-u", "--user", "-g", "--group", "-h", "--host", "-p", "--prompt", "-C", "--close-from",
		"-D", "--chdir", "-r", "--role", "-t", "--type", "-U", "--other-user", "-T", "--command-timeout",
	}},
	"time":    {valuedOptions: []string{"-f", "--format", "-o", "--output"}},
	"timeout": {valuedOptions: []string{"-s", "--signal", "-k", "--kill-after"}, operands: 1},
}

func (w wrapper) width(words []string) int {
	width := w.optionsEnd(words) + w.operands
	if width >= len(words) || slices.ContainsFunc(words[1:width], w.isLookup) {
		return 0
	} else {
		return width
	}
}

func (w wrapper) optionsEnd(words []string) int {
	index := 1
	for index < len(words) && strings.HasPrefix(words[index], "-") && words[index] != "--" {
		index += w.optionWidth(words[index])
	}
	if index < len(words) && words[index] == "--" {
		index++
	}
	return index
}

func (w wrapper) optionWidth(option string) int {
	if slices.Contains(w.valuedOptions, option) {
		return 2
	} else {
		return 1
	}
}

func (w wrapper) isLookup(word string) bool {
	return slices.Contains(w.lookups, word)
}
