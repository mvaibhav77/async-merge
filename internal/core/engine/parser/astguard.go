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
	return MemberKey(fmt.Sprintf("%s %s", b.Type, b.Name))
}

func MemberKeys(blocks []CodeBlock) map[MemberKey]struct{} {
	keys := make(map[MemberKey]struct{})
	for _, b := range blocks {
		if b.Name == "" || b.Name == "anonymous" {
			continue
		}
		keys[memberKey(b)] = struct{}{}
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
		if _, ok := actual[k]; !ok {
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
