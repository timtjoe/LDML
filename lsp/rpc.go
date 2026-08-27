package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// rpcMessage is the generic envelope for LSP's JSON-RPC 2.0 wire format.
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// rpcReader reads Content-Length framed JSON-RPC messages from an LSP client,
// exactly like every other LSP transport (VS Code, Neovim, Helix, ...) expects.
type rpcReader struct {
	r *bufio.Reader
}

func newRPCReader(r io.Reader) *rpcReader { return &rpcReader{r: bufio.NewReader(r)} }

func (rr *rpcReader) Read() (*rpcMessage, error) {
	contentLength := -1
	for {
		line, err := rr.r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			n, err := strconv.Atoi(strings.TrimSpace(line[len("content-length:"):]))
			if err != nil {
				return nil, fmt.Errorf("bad Content-Length header %q: %w", line, err)
			}
			contentLength = n
		}
	}
	if contentLength < 0 {
		return nil, fmt.Errorf("missing Content-Length header")
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(rr.r, body); err != nil {
		return nil, err
	}
	var msg rpcMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// rpcWriter writes Content-Length framed JSON-RPC messages to an LSP client.
type rpcWriter struct {
	w io.Writer
}

func newRPCWriter(w io.Writer) *rpcWriter { return &rpcWriter{w: w} }

func (rw *rpcWriter) send(v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(rw.w, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	_, err = rw.w.Write(body)
	return err
}

func (rw *rpcWriter) reply(id json.RawMessage, result any) error {
	return rw.send(rpcMessage{JSONRPC: "2.0", ID: id, Result: result})
}

func (rw *rpcWriter) replyError(id json.RawMessage, code int, message string) error {
	return rw.send(rpcMessage{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}})
}

func (rw *rpcWriter) notify(method string, params any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return rw.send(rpcMessage{JSONRPC: "2.0", Method: method, Params: raw})
}
