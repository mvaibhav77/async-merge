package parser

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"async-merge/internal/core/syntax"
)

type MemberKey string

func memberKey(b CodeBlock) MemberKey {
	if b.ParentName != "" {
		return MemberKey(fmt.Sprintf("%s %s %s", b.ParentName, b.Type, b.Name))
	}
	return MemberKey(fmt.Sprintf("%s %s", b.Type, b.Name))
}

func unqualifiedKey(k MemberKey) MemberKey {
	parts := strings.SplitN(string(k), " ", 3)
	if len(parts) == 3 {
		return MemberKey(parts[1] + " " + parts[2])
	}
	return k
}

func memberPresent(actual map[MemberKey]struct{}, expected MemberKey) bool {
	if _, ok := actual[expected]; ok {
		return true
	}
	if isQualifiedKey(expected) {
		return false
	}
	uq := unqualifiedKey(expected)
	if _, ok := actual[uq]; ok {
		return true
	}
	exp := string(expected)
	for k := range actual {
		ks := string(k)
		if ks == exp || ks == string(uq) || strings.HasSuffix(ks, " "+string(uq)) {
			return true
		}
	}
	return false
}

func isQualifiedKey(k MemberKey) bool {
	return len(strings.SplitN(string(k), " ", 3)) == 3
}

func MemberKeys(blocks []CodeBlock) map[MemberKey]struct{} {
	keys := make(map[MemberKey]struct{})
	for _, b := range blocks {
		if b.Name == "" || b.Name == "anonymous" {
			continue
		}
		k := memberKey(b)
		keys[k] = struct{}{}
		keys[unqualifiedKey(k)] = struct{}{}
	}
	return keys
}

func UnionMemberKeys(sets ...[]CodeBlock) map[MemberKey]struct{} {
	union := make(map[MemberKey]struct{})
	for _, blocks := range sets {
		for k := range MemberKeys(blocks) {
			union[k] = struct{}{}
		}
	}
	return union
}

func MissingMembers(merged []byte, filename string, expected map[MemberKey]struct{}) ([]MemberKey, error) {
	if len(expected) == 0 {
		return nil, nil
	}

	if os.Getenv("ASYNC_MERGE_SKIP_MEMBER_CHECK") != "" {
		return nil, nil
	}

	tsParser := syntax.GetSitterParser(filename)
	if tsParser == nil {
		return nil, nil
	}

	blocks, err := MapCleanFile(tsParser, merged)
	if err != nil {
		return nil, err
	}

	actual := MemberKeys(blocks)
	var missing []MemberKey
	for k := range expected {
		if !memberPresent(actual, k) {
			missing = append(missing, k)
		}
	}
	sort.Slice(missing, func(i, j int) bool { return missing[i] < missing[j] })
	return missing, nil
}

func FormatMissingMembers(missing []MemberKey) string {
	if len(missing) == 0 {
		return ""
	}
	parts := make([]string, len(missing))
	for i, k := range missing {
		parts[i] = string(k)
	}
	return strings.Join(parts, ", ")
}
