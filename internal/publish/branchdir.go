package publish

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const maxBranchDirBytes = 200

var errBranchTooLong = fmt.Errorf("the branch name is too long to record: its directory name would pass %d bytes", maxBranchDirBytes)

func EncodeBranch(name string) (string, error) {
	if name == "" {
		return "", errors.New("the branch name is empty")
	}
	var b strings.Builder
	for i := range len(name) {
		c := name[i]
		if literalBranchByte(c) || (c == '.' && i > 0 && i < len(name)-1 && name[i-1] != '.') {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "~%02X", c)
		}
	}
	if b.Len() > maxBranchDirBytes {
		return "", errBranchTooLong
	}
	return b.String(), nil
}

func DecodeBranch(dir string) (string, error) {
	invalid := errors.New("not a branch directory name")
	var b []byte
	for i := 0; i < len(dir); i++ {
		if dir[i] != '~' {
			b = append(b, dir[i])
			continue
		}
		if i+3 > len(dir) {
			return "", invalid
		}
		v, err := strconv.ParseUint(dir[i+1:i+3], 16, 8)
		if err != nil {
			return "", invalid
		}
		b = append(b, byte(v))
		i += 2
	}
	name := string(b)
	if encoded, err := EncodeBranch(name); err != nil || encoded != dir {
		return "", invalid
	}
	return name, nil
}

func literalBranchByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_'
}
