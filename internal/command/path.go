// Copyright (c) 2026 Joseph Hale
// SPDX-License-Identifier: MPL-2.0

package command

import (
	"os"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func pathOf(word *syntax.Word) string {
	path, isKnown := pathOfParts(word.Parts, wordStart)
	if isKnown {
		return path
	} else {
		return ""
	}
}

type place struct {
	isAtStart, isQuoted bool
}

var wordStart = place{isAtStart: true}

func (p place) at(index int) place {
	return place{isAtStart: p.isAtStart && index == 0, isQuoted: p.isQuoted}
}

func (p place) inQuotes() place {
	return place{isAtStart: p.isAtStart, isQuoted: true}
}

func pathOfParts(parts []syntax.WordPart, where place) (string, bool) {
	var path strings.Builder
	isKnown := true
	for index, part := range parts {
		piece, isPieceKnown := pathPiece(part, where.at(index))
		path.WriteString(piece)
		isKnown = isKnown && isPieceKnown
	}
	return path.String(), isKnown
}

func pathPiece(part syntax.WordPart, where place) (string, bool) {
	switch part := part.(type) {
	case *syntax.Lit:
		return part.Value, isPlain(part.Value, where)
	case *syntax.SglQuoted:
		return part.Value, !part.Dollar && isPlain(part.Value, where.inQuotes())
	case *syntax.DblQuoted:
		path, isKnown := pathOfParts(part.Parts, where.inQuotes())
		return path, isKnown && !part.Dollar
	case *syntax.ParamExp:
		home, err := os.UserHomeDir()
		return home, err == nil && where.isAtStart && isBareHome(part)
	default:
		return "", false
	}
}

func isPlain(text string, where place) bool {
	if where.isQuoted {
		return !strings.Contains(text, `\`) && !(where.isAtStart && strings.HasPrefix(text, "~"))
	} else {
		return !strings.ContainsAny(text, `\*?[]{}`)
	}
}

func isBareHome(expansion *syntax.ParamExp) bool {
	spelling := map[bool]string{true: "$HOME", false: "${HOME}"}[expansion.Short]
	width := int(expansion.End().Offset() - expansion.Pos().Offset())
	return expansion.Param != nil && expansion.Param.Value == "HOME" && width == len(spelling)
}
