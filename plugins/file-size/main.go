// Winc code plugin: shows the current file's size in the status bar.
//
// Winc starts this process and talks to it with JSON-RPC 2.0 over stdin/stdout,
// each message framed with a Content-Length header as in the Language Server Protocol.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  map[string]any  `json:"params"`
}

type notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   *rpcError       `json:"error,omitempty"`
	Result  any             `json:"result,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type statusParams struct {
	ID      string  `json:"id"`
	Text    *string `json:"text"`
	Tooltip *string `json:"tooltip,omitempty"`
	Align   string  `json:"align,omitempty"`
}

type state struct {
	out  io.Writer
	path string
}

func readMessage(r *bufio.Reader) (*message, error) {
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(name), "content-length") {
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, err
			}
			length = n
		}
	}
	if length < 0 {
		return nil, errors.New("missing Content-Length")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	var msg message
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func write(w io.Writer, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	frame := make([]byte, 0, len(body)+32)
	frame = append(frame, fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))...)
	frame = append(frame, body...)
	_, err = w.Write(frame)
	return err
}

func send(w io.Writer, method string, params any) error {
	return write(w, notification{JSONRPC: "2.0", Method: method, Params: params})
}

func (s *state) replyError(id json.RawMessage, code int, msg string) error {
	return write(s.out, response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}})
}

func human(size int64) string {
	const k = 1024
	switch {
	case size < k:
		return fmt.Sprintf("%d B", size)
	case size < k*k:
		return fmt.Sprintf("%.1f KB", float64(size)/k)
	case size < k*k*k:
		return fmt.Sprintf("%.1f MB", float64(size)/(k*k))
	default:
		return fmt.Sprintf("%.2f GB", float64(size)/(k*k*k))
	}
}

func commas(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(s[i])
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func (s *state) clearStatus() error {
	return send(s.out, "winc/setStatus", statusParams{ID: "size", Text: nil})
}

// refresh reads the size of s.path from disk and publishes it to the status bar.
// A non-nil newPath replaces the tracked path first.
func (s *state) refresh(newPath *string) error {
	if newPath != nil {
		s.path = *newPath
	}
	if s.path == "" {
		return s.clearStatus()
	}
	info, err := os.Stat(s.path)
	if err != nil {
		return s.clearStatus()
	}
	size := info.Size()
	text := human(size)
	tooltip := fmt.Sprintf("%s · %s 字节", filepath.Base(s.path), commas(size))
	return send(s.out, "winc/setStatus", statusParams{
		ID:      "size",
		Text:    &text,
		Tooltip: &tooltip,
		Align:   "left",
	})
}

func (s *state) handle(msg *message) (exit bool) {
	if msg.Method == "" {
		// An answer to a request this process sent.
		return false
	}
	params := msg.Params
	if params == nil {
		params = map[string]any{}
	}
	request := len(msg.ID) > 0 && string(msg.ID) != "null"
	switch msg.Method {
	case "winc/exit":
		return true
	case "winc/initialize", "winc/settingsChanged":
		_ = s.refresh(nil)
	case "winc/activeEditorChanged":
		// No path (image, terminal, untitled buffer) clears the status.
		p, ok := params["path"].(string)
		if !ok {
			p = ""
		}
		_ = s.refresh(&p)
	case "winc/documentSaved":
		if p, ok := params["path"].(string); ok && p == s.path {
			_ = s.refresh(nil)
		}
	default:
		if request {
			_ = s.replyError(msg.ID, -32601, msg.Method+" is not handled")
		}
	}
	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	st := &state{out: os.Stdout}
	for {
		msg, err := readMessage(reader)
		if err != nil {
			return
		}
		if st.handle(msg) {
			return
		}
	}
}
