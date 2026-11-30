package gameimpl

import (
	"testing"

	"gacha_srv/app/play/play"
)

func TestPlayPoolPrizesToDomainTotalPairs(t *testing.T) {
	prizes := []*play.PlayPoolPrize{{PrizeIndex: 1, Name: "3对", TargetValue: 3}}

	memoryMatch := playPoolPrizesToDomain("memorymatch", prizes)
	if len(memoryMatch) != 1 || memoryMatch[0].TotalPairCount != 3 {
		t.Fatalf("memorymatch total_pair_count = %+v", memoryMatch)
	}

	gashapon := playPoolPrizesToDomain("gashapon", prizes)
	if len(gashapon) != 1 || gashapon[0].TotalPairCount != -1 {
		t.Fatalf("gashapon should not copy targetValue into total_pair_count: %+v", gashapon)
	}
}
