package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func frame(t *testing.T, method string, params map[string]any) string {
	t.Helper()
	body, err := json.Marshal(message{JSONRPC: "2.0", Method: method, Params: params})
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body)) + string(body)
}

func decodeFrames(t *testing.T, raw string) []notification {
	t.Helper()
	var out []notification
	r := bufio.NewReader(strings.NewReader(raw))
	for {
		msg, err := readMessage(r)
		if err != nil {
			break
		}
		b, err := json.Marshal(msg)
		if err != nil {
			t.Fatal(err)
		}
		var n notification
		if err := json.Unmarshal(b, &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

func TestHumanAndCommas(t *testing.T) {
	for _, tc := range []struct {
		size int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{2048, "2.0 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.00 GB"},
	} {
		if got := human(tc.size); got != tc.want {
			t.Errorf("human(%d) = %q, want %q", tc.size, got, tc.want)
		}
	}
	if got := commas(3289); got != "3,289" {
		t.Errorf("commas(3289) = %q, want 3,289", got)
	}
}

func TestProtocolFlow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 2048), 0600); err != nil {
		t.Fatal(err)
	}

	input := frame(t, "winc/activeEditorChanged", map[string]any{"path": path}) +
		frame(t, "winc/statusClicked", map[string]any{"id": "size"}) +
		frame(t, "winc/documentSaved", map[string]any{"path": filepath.Join(dir, "other.txt")}) +
		frame(t, "winc/documentSaved", map[string]any{"path": path}) +
		frame(t, "winc/activeEditorChanged", map[string]any{"path": ""}) +
		frame(t, "winc/activeEditorChanged", map[string]any{"path": path}) +
		frame(t, "winc/activeEditorChanged", map[string]any{}) +
		frame(t, "winc/exit", map[string]any{})

	r := bufio.NewReader(strings.NewReader(input))
	var out bytes.Buffer
	st := &state{out: &out}
	for {
		msg, err := readMessage(r)
		if err != nil {
			t.Fatalf("readMessage: %v", err)
		}
		if st.handle(msg) {
			break
		}
	}

	got := decodeFrames(t, out.String())
	wantMethods := []string{"winc/setStatus", "winc/setStatus", "winc/setStatus", "winc/setStatus", "winc/setStatus"}
	if len(got) != len(wantMethods) {
		t.Fatalf("got %d messages, want %d: %s", len(got), len(wantMethods), out.String())
	}
	for i, want := range wantMethods {
		if got[i].Method != want {
			t.Errorf("message %d method = %q, want %q", i, got[i].Method, want)
		}
		if got[i].JSONRPC != "2.0" {
			t.Errorf("message %d jsonrpc = %q, want 2.0", i, got[i].JSONRPC)
		}
	}
	var status statusParams
	b, _ := json.Marshal(got[0].Params)
	if err := json.Unmarshal(b, &status); err != nil {
		t.Fatal(err)
	}
	if status.ID != "size" || status.Text == nil || *status.Text != "2.0 KB" || status.Align != "left" {
		t.Errorf("first status = %+v", status)
	}
	if status.Tooltip == nil || *status.Tooltip != "sample.txt · 2,048 字节" {
		t.Errorf("tooltip = %v", status.Tooltip)
	}
	// Empty path, a real path again, then a missing path: cleared, set, cleared.
	for _, i := range []struct {
		index   int
		cleared bool
	}{{2, true}, {3, false}, {4, true}} {
		b, _ = json.Marshal(got[i.index].Params)
		if err := json.Unmarshal(b, &status); err != nil {
			t.Fatal(err)
		}
		if i.cleared && status.Text != nil {
			t.Errorf("message %d cleared status text = %v, want null", i.index, *status.Text)
		}
		if !i.cleared && (status.Text == nil || *status.Text != "2.0 KB") {
			t.Errorf("message %d status text = %v, want 2.0 KB", i.index, status.Text)
		}
	}
}

func TestAnswersUnknownRequest(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":7,"method":"winc/unknown","params":{"future":1}}`
	input := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body) +
		frame(t, "winc/futureNotification", map[string]any{"future": true}) +
		frame(t, "winc/exit", map[string]any{})

	r := bufio.NewReader(strings.NewReader(input))
	var out bytes.Buffer
	st := &state{out: &out}
	for {
		msg, err := readMessage(r)
		if err != nil {
			t.Fatalf("readMessage: %v", err)
		}
		if st.handle(msg) {
			break
		}
	}

	raw := out.String()
	_, body, ok := strings.Cut(raw, "\r\n\r\n")
	if !ok {
		t.Fatalf("no frame in %q", raw)
	}
	if rest := body; strings.Contains(rest, "Content-Length:") {
		t.Fatalf("expected one frame, got %q", raw)
	}
	var resp response
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.JSONRPC != "2.0" || string(resp.ID) != "7" || resp.Error == nil || resp.Error.Code != -32601 {
		t.Errorf("response = %+v", resp)
	}
}
