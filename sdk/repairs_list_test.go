package sdk

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ListRepairs sends exactly one chain parameter, whether or not the process
// chain is set (testnet nodes set it; the double "?chain=" left every store
// with an empty repair list on testnet, 2026-11-29 drill).
func TestListRepairsSendsOneChainParam(t *testing.T) {
	var got []string
	var raw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw = r.URL.RawQuery
		got = r.URL.Query()["chain"]
		w.Write([]byte(`[{"pieceSerial":5,"slot":3}]`))
	}))
	defer srv.Close()

	old := chaintype
	defer func() { chaintype = old }()
	for _, c := range []struct{ global, arg, want string }{
		{"base-sepolia", "base-sepolia", "base-sepolia"}, // how the store calls it on testnet
		{"base-sepolia", "", "base-sepolia"},
		{"", "base-sepolia", "base-sepolia"},
		{"base", "base-sepolia", "base-sepolia"}, // the argument wins
	} {
		chaintype = c.global
		list, err := ListRepairs(srv.URL, c.arg)
		if err != nil || len(list) != 1 || list[0].PieceSerial != 5 {
			t.Fatalf("global %q arg %q: %v %+v", c.global, c.arg, err, list)
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("global %q arg %q: query %q, chain params %q, want one %q", c.global, c.arg, raw, got, c.want)
		}
	}
}
