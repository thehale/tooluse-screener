// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package command_test

import (
	"testing"

	"github.com/thehale/tooluse-screener/internal/command"
)

func TestUnwrapped(t *testing.T) {
	t.Run("a wrapper and its options come off", func(t *testing.T) {
		unwraps(t, "timeout 120 git clone x", "git clone x")
		unwraps(t, "timeout --signal=KILL -k 5 2m git clone x", "git clone x")
		unwraps(t, "nice -n 5 -- git clone x", "git clone x")
	})

	t.Run("wrappers come off one after another", func(t *testing.T) {
		unwraps(t, "nohup timeout 5 command git clone x", "git clone x")
	})

	t.Run("assignments stay with the command", func(t *testing.T) {
		unwraps(t, "A=1 env -u B C=2 git clone x", "A=1 C=2 git clone x")
	})

	t.Run("a command with no wrapper is not unwrapped", func(t *testing.T) {
		staysWrapped(t, "git clone x")
		staysWrapped(t, "A=1 git clone x")
	})

	t.Run("a wrapper that runs nothing is not unwrapped", func(t *testing.T) {
		staysWrapped(t, "timeout 5")
		staysWrapped(t, "env")
		staysWrapped(t, "command -v git")
	})
}

func unwraps(t *testing.T, text, wanted string) {
	t.Helper()
	inner, isWrapped := command.Command{Text: text}.Unwrapped()
	if !isWrapped || inner.Text != wanted {
		t.Errorf("Unwrapped(%q) = %q, %v, wanted %q, true", text, inner.Text, isWrapped, wanted)
	}
}

func staysWrapped(t *testing.T, text string) {
	t.Helper()
	if inner, isWrapped := (command.Command{Text: text}).Unwrapped(); isWrapped {
		t.Errorf("Unwrapped(%q) = %q, wanted it left as it is", text, inner.Text)
	}
}
