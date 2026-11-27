package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type counters struct {
	Input  *int64 `json:"input_tokens,omitempty"`
	Read   *int64 `json:"cache_read_input_tokens,omitempty"`
	Write  *int64 `json:"cache_creation_input_tokens,omitempty"`
	Output *int64 `json:"output_tokens,omitempty"`
}
type requestRecord struct {
	Started   time.Time `json:"started"`
	Model     string    `json:"model,omitempty"`
	Requested string    `json:"requested,omitempty"`
	Status    int       `json:"status"`
	Complete  bool      `json:"complete"`
	Duration  int64     `json:"duration"`
	First     *int64    `json:"first,omitempty"`
	Usage     counters  `json:"usage"`
}

func (m *counters) merge(v counters) {
	if v.Input != nil {
		m.Input = v.Input
	}
	if v.Read != nil {
		m.Read = v.Read
	}
	if v.Write != nil {
		m.Write = v.Write
	}
	if v.Output != nil {
		m.Output = v.Output
	}
}

// Inspect a bounded copy of response bytes as the transport streams them.
// No prompt, generated text, tool arguments, or account data enters the ledger.
type observation struct {
	io.ReadCloser
	store                *store
	record               requestRecord
	client               string
	generation           uint64
	sse                  bool
	pending              []byte
	discard              bool
	eof, stopped, failed bool
}

func (s *store) observe(resp *http.Response, id, model string, generation uint64, start time.Time) {
	resp.Body = &observation{ReadCloser: resp.Body, store: s, client: id, generation: generation, record: requestRecord{Started: start, Status: resp.StatusCode, Requested: model},
		sse: strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream")}
}

type messageInfo struct {
	Model string
	Usage counters
}

func (o *observation) sample(data []byte) {
	var v struct {
		Type    string
		Model   string
		Usage   counters
		Message messageInfo
	}
	if json.Unmarshal(data, &v) != nil {
		return
	}
	if v.Model != "" {
		o.record.Model = v.Model
	}
	if v.Message.Model != "" {
		o.record.Model = v.Message.Model
	}
	o.record.Usage.merge(v.Message.Usage)
	o.record.Usage.merge(v.Usage)
	if o.record.First == nil && v.Type == "content_block_delta" {
		t := time.Since(o.record.Started).Milliseconds()
		o.record.First = &t
	}
	if v.Type == "message_stop" {
		o.stopped = true
	}
	if v.Type == "error" {
		o.failed = true
	}
}
func (o *observation) ingest(data []byte) {
	const maxLine = 256 << 10
	if !o.sse {
		if !o.discard {
			if len(o.pending)+len(data) <= 4<<20 {
				o.pending = append(o.pending, data...)
			} else {
				o.pending = nil
				o.discard = true
			}
		}
		return
	}
	for len(data) > 0 {
		n := bytes.IndexByte(data, '\n')
		piece := data
		if n >= 0 {
			piece = data[:n]
		}
		if !o.discard {
			if len(o.pending)+len(piece) <= maxLine {
				o.pending = append(o.pending, piece...)
			} else {
				o.pending = nil
				o.discard = true
			}
		}
		if n < 0 {
			return
		}
		if !o.discard {
			if raw, ok := bytes.CutPrefix(o.pending, []byte("data:")); ok {
				o.sample(bytes.TrimSpace(raw))
			}
		}
		o.pending = o.pending[:0]
		o.discard = false
		data = data[n+1:]
	}
}
func (o *observation) Read(p []byte) (int, error) {
	n, err := o.ReadCloser.Read(p)
	if n > 0 && o.record.Status < 300 {
		o.ingest(p[:n])
	}
	if err == io.EOF {
		o.eof = true
	}
	return n, err
}
func (o *observation) Close() error {
	err := o.ReadCloser.Close()
	if !o.sse && o.eof && !o.discard && o.record.Status < 300 {
		o.sample(o.pending)
	}
	o.pending = nil
	o.record.Duration = time.Since(o.record.Started).Milliseconds()
	o.record.Complete = o.eof && !o.failed && (!o.sse || o.stopped)
	o.store.remember(o.client, o.generation, o.record)
	return err
}
func (s *store) remember(id string, generation uint64, r requestRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if generation != s.generation || r.Started.Before(s.records[id].Started) {
		return
	}
	if s.records == nil {
		s.records = make(map[string]requestRecord)
	}
	s.records[id] = r
}
