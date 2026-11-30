package strings

import (
	"errors"
	"fmt"
	"strings"

	"github.com/codeshelldev/goplater/pkg/gplt"
	"github.com/codeshelldev/goplater/pkg/gplt/plugins"
)

var FuncSet = plugins.NewFuncSet(
	trimFunc,
	trimSpaceFunc,

	upperFunc, 
	lowerFunc, 

	containsFunc, 
	countFunc, 

	hasPrefixFunc, 
	hasSuffixFunc, 

	isEmptyFunc, 

	replaceFunc, 

	splitFunc, 

	afterFunc,
	afterLastFunc,
	beforeFunc,
	beforeLastFunc,
	betweenFunc,

	trimPrefixFunc,
	trimSuffixFunc,

	sliceFunc, 

	joinFunc, 

	repeatFunc, 

	concatFunc, 

	indexOfFunc,
)

// Trims space from a string (leading and trailing).
//
// @param str string
// @returns string
var trimSpaceFunc = plugins.NewFunc("trimSpace", trimSpace)

func trimSpace(_ *gplt.Runtime, _ *gplt.Context, str string) string	 {
	return strings.TrimSpace(str)
}

// Trims all chars defined in the cutset param from a string (leading and trailing).
//
// @param str string
// @param cutset string
// @returns string
var trimFunc = plugins.NewFunc("trim", trim)

func trim(_ *gplt.Runtime, _ *gplt.Context, str string, cutset string) string  {
	return strings.Trim(str, cutset)
}

// Uppercases a string.
//
// @param str string
// @returns string
var upperFunc = plugins.NewFunc("upper", upper)

func upper(_ *gplt.Runtime, _ *gplt.Context, str string) string	 {
	return strings.ToUpper(str)
}

// Lowercases a string.
//
// @param str string
// @returns string
var lowerFunc = plugins.NewFunc("lower", lower)

func lower(_ *gplt.Runtime, _ *gplt.Context, str string) string	 {
	return strings.ToLower(str)
}

// Returns whether a string contains the given substring.
//
// @param str string
// @param sub string
// @returns bool
var containsFunc = plugins.NewFunc("contains", contains)

func contains(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) bool  {
	return strings.Contains(str, sub)
}

// Counts all occurences of a substring in the given string.
//
// @param str string
// @param sub string
// @returns int
var countFunc = plugins.NewFunc("count", count)

func count(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) int  {
	return strings.Count(str, sub)
}

// Returns whether a string starts with the given prefix.
//
// @param str string
// @param prefix string
// @returns bool
var hasPrefixFunc = plugins.NewFunc("hasPrefix", hasPrefix)

func hasPrefix(_ *gplt.Runtime, _ *gplt.Context, str string, prefix string) bool  {
	return strings.HasPrefix(str, prefix)
}

// Returns whether a string ends with the given suffix.
//
// @param str string
// @param suffix string
// @returns bool
var hasSuffixFunc = plugins.NewFunc("hasSuffix", hasSuffix)

func hasSuffix(_ *gplt.Runtime, _ *gplt.Context, str string, suffix string) bool  {
	return strings.HasSuffix(str, suffix)
}

// Returns whether the given string is empty.
//
// @param str string
// @returns bool
var isEmptyFunc = plugins.NewFunc("isEmpty", isEmpty)

func isEmpty(_ *gplt.Runtime, _ *gplt.Context, str string) bool	 {
	return str == ""
}

// Replaces all occurences of old with new.
//
// @param str string
// @param old string
// @param new string
// @returns string
var replaceFunc = plugins.NewFunc("replace", replace)

func replace(_ *gplt.Runtime, _ *gplt.Context, str string, old string, new string) string  {
	return strings.ReplaceAll(str, old, new)
}
// Split a string by the given seperator.
//
// @param str string
// @param sep string
// @returns []string
var splitFunc = plugins.NewFunc("split", split)

func split(_ *gplt.Runtime, _ *gplt.Context, str string, sep string) []string  {
	return strings.Split(str, sep)
}

// Returns the string after the given substring in a string.
//
// @param str string
// @param sub string
// @returns string
var afterFunc = plugins.NewFunc("after", after)

func after(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string	 {
	_, a, found := strings.Cut(str, sub)
	if !found {
		return str
	}
	return a
}

// Returns the string after the last occurrence of the given substring.
//
// @param str string
// @param sub string
// @returns string
var afterLastFunc = plugins.NewFunc("afterLast", afterLast)

func afterLast(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string {
	i := strings.LastIndex(str, sub)
	if i == -1 {
		return str
	}
	return str[i + len(sub):]
}

// Returns the string before the given substring in a string.
//
// @param str string
// @param sub string
// @returns string
var beforeFunc = plugins.NewFunc("before", before)

func before(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string  {
	b, _, found := strings.Cut(str, sub)
	if !found {
		return str
	}
	return b
}

// Returns the string before the last occurrence of the given substring.
//
// @param str string
// @param sub string
// @returns string
var beforeLastFunc = plugins.NewFunc("beforeLast", beforeLast)

func beforeLast(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string {
	i := strings.LastIndex(str, sub)
	if i == -1 {
		return str
	}
	return str[:i]
}

// Returns the substring between the start and end substring.
//
// @param str string
// @param startSub string
// @param endSub string
// @returns string
var betweenFunc = plugins.NewFunc("between", between)

func between(_ *gplt.Runtime, _ *gplt.Context, str string, startSub, endSub string) string	{
	after, okAfter := strings.CutPrefix(str, startSub)

	if !okAfter {
		return ""
	}

	before, okBefore := strings.CutSuffix(after, endSub)

	if !okBefore {
		return ""
	}

	return before
}

// Removes a substring at the start of the given string.
//
// @param str string
// @param sub string
// @returns string
var trimPrefixFunc = plugins.NewFunc("trimPrefix", trimPrefix)

func trimPrefix(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string  {
	after, _ := strings.CutPrefix(str, sub)

	return after
}

// Removes a substring at the end of the given string.
//
// @param str string
// @param sub string
// @returns string
var trimSuffixFunc = plugins.NewFunc("trimSuffix", trimSuffix)

func trimSuffix(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) string  {
	before, _ := strings.CutSuffix(str, sub)

	return before
}


// Slices a string based on start and end index.
//
// @param str string
// @param start int
// @param end int
// @returns string
var sliceFunc = plugins.NewFunc("substr", substr)

func substr(_ *gplt.Runtime, _ *gplt.Context, str string, start int, end int) string  {
	return str[start:end]
}

// Joins multiple strings together by the given separator.
//
// @param sep string
// @param strs []string
// @returns string
var joinFunc = plugins.NewFunc("join", joinStrings, joinAny, joinVariadic)

func joinStrings(_ *gplt.Runtime, _ *gplt.Context, sep string, list []string) string {
	return strings.Join(list, sep)
}

func joinAny(_ *gplt.Runtime, _ *gplt.Context, sep string, list []any) string {
	return strings.Join(toStringSlice(list), sep)
}

func joinVariadic(_ *gplt.Runtime, _ *gplt.Context, sep string, args ...any) string {
	return strings.Join(toStringSlice(args), sep)
}

// Repeat a string n times.
//
// @param str string
// @param count int
// @returns string
// @returns error
var repeatFunc = plugins.NewFunc("repeat", repeat)

const MAX_REPEAT_SIZE = 10 << 20 // 10MB

func repeat(_ *gplt.Runtime, _ *gplt.Context, str string, count int) (string, error) {
	if count < 0 {
		return "", errors.New("negative count")
	}

	if len(str) > 0 && count > MAX_REPEAT_SIZE/len(str) {
		return "", fmt.Errorf("result exceeds %d bytes", MAX_REPEAT_SIZE)
	}
	
	return strings.Repeat(str, count), nil
}

func toStringSlice(values []any) []string {
	out := make([]string, len(values))

	for i, v := range values {
		out[i] = fmt.Sprint(v)
	}

	return out
}

// Concat strings together (join without sep).
//
// @param strs []string
// @returns string
var concatFunc = plugins.NewFunc("concat", concatStrings, concatAny, concatVariadic)

func concatStrings(_ *gplt.Runtime, _ *gplt.Context, list []string) string {
	return strings.Join(list, "")
}

func concatAny(_ *gplt.Runtime, _ *gplt.Context, list []any) string {
	return strings.Join(toStringSlice(list), "")
}

func concatVariadic(_ *gplt.Runtime, _ *gplt.Context, args ...any) string {
	return strings.Join(toStringSlice(args), "")
}

var indexOfFunc = plugins.NewFunc("indexOf", indexOf)

func indexOf(_ *gplt.Runtime, _ *gplt.Context, str string, sub string) int	{
	return strings.Index(str, sub)
}
