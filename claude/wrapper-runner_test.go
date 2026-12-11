// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package claude_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/agent/claude"
)

// fakeWrapper is a minimal stand-in for the claude-wrapper HTTP surface: the
// collection, one session's event stream and its message/stop routes.
type fakeWrapper struct {
	mu          sync.Mutex
	spawnBody   map[string]any
	messageBody map[string]any
	stopped     bool
	sessions    []map[string]any
	events      []string
	spawnStatus int
	spawnError  string
}

func (f *fakeWrapper) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/1.0/sessions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			f.mu.Lock()
			_ = json.NewDecoder(r.Body).Decode(&f.spawnBody)
			status := f.spawnStatus
			errBody := f.spawnError
			f.mu.Unlock()
			if status != 0 && status != http.StatusCreated {
				w.WriteHeader(status)
				fmt.Fprintf(w, `{"error":{"code":"Bad Request","message":%q}}`, errBody)
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "sess-1", "state": "starting", "cwd": "/tmp/agent",
			})
		case http.MethodGet:
			f.mu.Lock()
			sessions := f.sessions
			f.mu.Unlock()
			_ = json.NewEncoder(w).Encode(sessions)
		}
	})
	mux.HandleFunc("/api/1.0/sessions/sess-1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			f.mu.Lock()
			f.stopped = true
			f.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		}
	})
	mux.HandleFunc(
		"/api/1.0/sessions/sess-1/message",
		func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			_ = json.NewDecoder(r.Body).Decode(&f.messageBody)
			f.mu.Unlock()
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"status":"sent"}`))
		},
	)
	mux.HandleFunc("/api/1.0/sessions/sess-1/events", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		events := f.events
		f.mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for i, event := range events {
			fmt.Fprintf(w, "id: %d\ndata: %s\n\n", i, event)
		}
		fmt.Fprint(w, "event: end\ndata: {}\n\n")
	})
	return mux
}

var _ = Describe("WrapperClaudeRunner", func() {
	var (
		ctx     context.Context
		wrapper *fakeWrapper
		server  *httptest.Server
		config  claude.ClaudeRunnerConfig
	)

	BeforeEach(func() {
		ctx = context.Background()
		wrapper = &fakeWrapper{
			sessions: []map[string]any{
				{"id": "sess-1", "state": "idle", "cwd": "/tmp/agent"},
			},
			events: []string{
				`{"type":"system","session_id":"cli-1"}`,
				`{"type":"assistant","message":{"content":[{"type":"text","text":"working"}]}}`,
				`{"type":"result","result":"done","session_id":"cli-1","usage":{"input_tokens":7,"output_tokens":3},"num_turns":1}`,
			},
		}
		server = httptest.NewServer(wrapper.handler())
		config = claude.ClaudeRunnerConfig{
			AllowedTools:     claude.AllowedTools{"Read", "Bash(git:*)"},
			Model:            claude.OpusClaudeModel,
			WorkingDirectory: claude.AgentDir("/tmp/agent"),
			Env:              map[string]string{"ANTHROPIC_BASE_URL": "http://router"},
		}
	})

	AfterEach(func() {
		server.Close()
	})

	It("returns the turn's result read from the event stream", func() {
		result, err := claude.NewWrapperClaudeRunner(server.URL, config).Run(ctx, "do it")
		Expect(err).To(BeNil())
		Expect(result.Result).To(Equal("done"))
		Expect(result.SessionID).To(Equal("cli-1"))
		Expect(result.InputTokens).To(Equal(int64(7)))
		Expect(result.OutputTokens).To(Equal(int64(3)))
		Expect(result.NumTurns).To(Equal(int64(1)))
	})

	// dontAsk refuses an unlisted tool, so the allowlist and the mode must reach
	// the wrapper together or the child either cannot act or is silently widened.
	It("spawns with the allowlist and dontAsk", func() {
		_, err := claude.NewWrapperClaudeRunner(server.URL, config).Run(ctx, "do it")
		Expect(err).To(BeNil())
		Expect(wrapper.spawnBody["permission_mode"]).To(Equal("dontAsk"))
		Expect(wrapper.spawnBody["allowed_tools"]).To(Equal([]any{"Read", "Bash(git:*)"}))
		Expect(wrapper.spawnBody["cwd"]).To(Equal("/tmp/agent"))
		Expect(wrapper.spawnBody["model"]).To(Equal("opus"))
	})

	It("delivers the prompt as the session's turn", func() {
		_, err := claude.NewWrapperClaudeRunner(server.URL, config).Run(ctx, "do it")
		Expect(err).To(BeNil())
		Expect(wrapper.messageBody["text"]).To(Equal("do it"))
	})

	It("stops the child when the run ends", func() {
		_, err := claude.NewWrapperClaudeRunner(server.URL, config).Run(ctx, "do it")
		Expect(err).To(BeNil())
		Expect(wrapper.stopped).To(BeTrue())
	})

	It("reports a refused spawn as an error", func() {
		wrapper.spawnStatus = http.StatusBadRequest
		wrapper.spawnError = "allowed tool begins with '-'"
		_, err := claude.NewWrapperClaudeRunner(server.URL, config).Run(ctx, "do it")
		Expect(err).NotTo(BeNil())
		Expect(err.Error()).To(ContainSubstring("allowed tool begins with '-'"))
	})
})
