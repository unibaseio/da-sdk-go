package contract

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// a node whose blocks are: latest 100, safe 90, finalized 50; tags off when
// noTags (answers the tag requests with a JSON-RPC error)
func tagNode(t *testing.T, noTags bool) *ContractManage {
	return tagNodeGenesis(t, noTags, false)
}

// genesisTags: the tags answer block 0, as anvil does without an L1
func tagNodeGenesis(t *testing.T, noTags, genesisTags bool) *ContractManage {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Params []json.RawMessage `json:"params"`
		}
		json.Unmarshal(b, &req)
		resp := map[string]interface{}{"jsonrpc": "2.0", "id": req.ID}
		header := func(n string) map[string]interface{} {
			return map[string]interface{}{"number": n, "parentHash": "0x" + zeros(64),
				"difficulty": "0x1", "gasLimit": "0x1", "gasUsed": "0x0", "timestamp": "0x1", "extraData": "0x",
				"miner": "0x" + zeros(40), "sha3Uncles": "0x1dcc4de8dec75d7aab85b567b6ccd41ad312451b948a7413f0a142fd40d49347",
				"stateRoot": "0x" + zeros(64), "transactionsRoot": "0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421",
				"receiptsRoot": "0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421", "logsBloom": "0x" + zeros(512),
				"mixHash": "0x" + zeros(64), "nonce": "0x0000000000000000"}
		}
		switch req.Method {
		case "eth_blockNumber":
			resp["result"] = "0x64"
		case "eth_getBlockByNumber":
			var tag string
			json.Unmarshal(req.Params[0], &tag)
			switch {
			case genesisTags && (tag == "safe" || tag == "finalized"):
				resp["result"] = header("0x0")
			case noTags && (tag == "safe" || tag == "finalized"):
				resp["error"] = map[string]interface{}{"code": -32602, "message": "invalid block number"}
			case tag == "safe":
				resp["result"] = header("0x5a")
			case tag == "finalized":
				resp["result"] = header("0x32")
			default:
				resp["result"] = header("0x64")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	t.Cleanup(srv.Close)
	return &ContractManage{RPCForFilterLog: srv.URL, filterRPCs: []string{srv.URL}}
}

func zeros(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = '0'
	}
	return string(b)
}

func TestSyncHead(t *testing.T) {
	for _, c := range []struct {
		confirm string
		noTags  bool
		want    uint64
	}{
		{"", false, 90},          // default: safe
		{"safe", false, 90},      //
		{"finalized", false, 50}, //
		{"latest", false, 100},   //
		{"12", false, 88},        // 12 behind the head
		{"", true, 95},           // no tags: head less 5, as before
	} {
		t.Setenv("SYNC_CONFIRM", c.confirm)
		got, err := tagNode(t, c.noTags).SyncHead(t.Context())
		if err != nil || got != c.want {
			t.Errorf("SYNC_CONFIRM=%q noTags=%v: %d %v, want %d", c.confirm, c.noTags, got, err, c.want)
		}
	}
	t.Setenv("SYNC_CONFIRM", "")
	if got, err := tagNodeGenesis(t, false, true).SyncHead(t.Context()); err != nil || got != 95 {
		t.Errorf("anvil-like node: %d %v, want 95", got, err)
	}
	t.Setenv("SYNC_CONFIRM", "soon")
	if _, err := tagNode(t, false).SyncHead(t.Context()); err == nil {
		t.Error("a bad SYNC_CONFIRM was taken")
	}
}
