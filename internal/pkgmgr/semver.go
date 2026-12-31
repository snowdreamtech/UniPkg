// Copyright (c) 2026 SnowdreamTech. All rights reserved.
// Licensed under the MIT License. See LICENSE file in the project root for full license information.

package pkgmgr

import (
	"fmt"
	"strconv"
	"strings"
)

type parsedSemVer struct {
	major int
	minor int
	patch int
	pre   string
}

func parseSemVer(v string) (parsedSemVer, error) {
	v = strings.TrimSpace(v)
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return parsedSemVer{}, fmt.Errorf("invalid semver %q", v)
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return parsedSemVer{}, fmt.Errorf("invalid semver numbers in %q", v)
	}
	return parsedSemVer{major: maj, minor: min, patch: pat, pre: pre}, nil
}

// CompareSemVer returns -1 if a < b, 0 if a == b, +1 if a > b.
func CompareSemVer(a, b string) (int, error) {
	pa, err := parseSemVer(a)
	if err != nil {
		return 0, err
	}
	pb, err := parseSemVer(b)
	if err != nil {
		return 0, err
	}
	if pa.major != pb.major {
		return cmpInt(pa.major, pb.major), nil
	}
	if pa.minor != pb.minor {
		return cmpInt(pa.minor, pb.minor), nil
	}
	if pa.patch != pb.patch {
		return cmpInt(pa.patch, pb.patch), nil
	}
	if pa.pre == pb.pre {
		return 0, nil
	}
	if pa.pre == "" {
		return 1, nil // release > prerelease
	}
	if pb.pre == "" {
		return -1, nil
	}
	return strings.Compare(pa.pre, pb.pre), nil
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
