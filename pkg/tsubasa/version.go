package tsubasa

import (
	"regexp"
	"strconv"
)

// After rc.3, Tsubasa switched to generation.build. Builds start at 01
// and are zero-padded to at least two digits in both tags and asset names.
var generationTag = regexp.MustCompile(`^v([1-9][0-9]{2,})\.(0[1-9]|[1-9][0-9]+)$`)

// Compare the two numbers separately: v310.100 is newer than v310.34.
// Legacy releases and unknown tags have neither capability.
type Release struct{ Generation, Build int }

func ParseRelease(tag string) Release {
	match := generationTag.FindStringSubmatch(tag)
	if match == nil {
		return Release{}
	}
	generation, err := strconv.ParseInt(match[1], 10, 32)
	build, buildErr := strconv.ParseInt(match[2], 10, 32)
	if err != nil || buildErr != nil || generation < 300 {
		return Release{}
	}
	return Release{int(generation), int(build)}
}

func (r Release) atLeast(generation, build int) bool {
	return r.Generation > generation || r.Generation == generation && r.Build >= build
}

func (r Release) LinkIP() bool        { return r.atLeast(310, 34) }
func (r Release) AutoObfs() bool      { return r.atLeast(312, 25) }
func Generation(tag string) int       { return ParseRelease(tag).Generation }
func IsGenerationTag(tag string) bool { return Generation(tag) != 0 }
