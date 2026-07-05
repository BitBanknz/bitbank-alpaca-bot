package alpaca

import "testing"

func TestAlpacaSymbol(t *testing.T) {
	if got := alpacaSymbol("BTC_USDT"); got != "BTC/USDT" {
		t.Fatalf("symbol=%s", got)
	}
}

func TestSafeClientOrderID(t *testing.T) {
	if got := safeClientOrderID("bb:bad/id", 20); got != "bbbadid" {
		t.Fatalf("id=%s", got)
	}
}
