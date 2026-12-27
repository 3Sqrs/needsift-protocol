package protocol

import (
	"testing"
	"time"
)

func TestProtocol(t *testing.T) {
	now := time.Unix(0, 0)
	if voteWeight(now, now) != 0.25 || voteWeight(now.Add(24*time.Hour), now) != 1 {
		t.Fatal("vote weight")
	}
	if calculateRanking(rankingInputs{}) != 3 {
		t.Fatal("untracked social baseline")
	}
	in := rankingInputs{uptime: 100, maintenance: 100, quality: 100, social: 100, socialTracked: true, weightedVotes: 20, healthyLinks: 2, linkTypes: 2, hasLogo: true, screenshots: 3, descriptionLen: 300, hasTagline: true, hasCategory: true}
	if calculateRanking(in) != 100 {
		t.Fatal("maximum")
	}
	in.weightedVotes = 0
	if calculateRanking(in) != 85 {
		t.Fatal("no votes")
	}
}
