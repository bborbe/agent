// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package claude

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/bborbe/errors"
	"github.com/golang/glog"
)

const (
	// wrapperSessionsPath is the wrapper's session collection. The one-shot
	// runner reaches it the same way the interactive service does.
	wrapperSessionsPath = "/api/1.0/sessions"
	// wrapperRequestTimeout bounds every non-streaming call. A turn streams on
	// its own connection, so this never caps a long turn.
	wrapperRequestTimeout = 30 * time.Second
	// wrapperStopGrace bounds the stop call that ends a run's child. It runs on
	// the failure path too, where the caller's context may already be dead, so
	// it gets its own background context.
	wrapperStopGrace = 10 * time.Second
)

// NewWrapperClaudeRunner returns a ClaudeRunner whose child is spawned and
// supervised by a claude-wrapper daemon at baseURL (e.g.
// "http://127.0.0.1:18090").
//
// It is the pod-local migration of the one-shot runner: the same
// ClaudeRunnerConfig, but the child is a wrapper session instead of a direct
// `claude` exec. The wrapper owns the process, so the session's state is
// readable from the wrapper rather than inferred from a transcript — which is
// the whole point of routing a job through it.
//
// config.AllowedTools is carried as the child's --allowedTools and forces
// permission_mode=dontAsk, because the wrapper's default mode
// (bypassPermissions) would silently widen a restricted child.
func NewWrapperClaudeRunner(baseURL string, config ClaudeRunnerConfig) ClaudeRunner {
	return &wrapperRunner{
		baseURL: strings.TrimRight(baseURL, "/"),
		config:  config,
		client:  &http.Client{Timeout: wrapperRequestTimeout},
	}
}

type wrapperRunner struct {
	baseURL string
	config  ClaudeRunnerConfig
	client  *http.Client
}

// wrapperSession is the subset of the wrapper's Session record this runner
// reads: the id to address the session by, the state to report, and the cwd.
type wrapperSession struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Cwd   string `json:"cwd"`
}

// spawnOptions is the subset of the wrapper's SpawnOptions this runner sends.
type spawnOptions struct {
	Cwd            string            `json:"cwd"`
	Model          string            `json:"model"`
	PermissionMode string            `json:"permission_mode,omitempty"`
	AllowedTools   []string          `json:"allowed_tools,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Label          string            `json:"label,omitempty"`
	Mode           string            `json:"mode,omitempty"`
}

// Run spawns one wrapper session, delivers the prompt as its opening turn, and
// returns that turn's result.
//
// The turn's answer arrives on the session's event stream, not as the message
// call's response: the wrapper's message route is fire-and-forget (202), so the
// result is read from the child's own `result` event. The subscription is
// opened BEFORE the message is sent so no event can be missed; the wrapper also
// replays what it already holds, which makes the order safe either way.
func (r *wrapperRunner) Run(ctx context.Context, prompt string) (*ClaudeResult, error) {
	id, err := r.spawn(ctx)
	if err != nil {
		return nil, err
	}
	// The child is stopped whatever happens next: a run that failed mid-turn
	// must not leave a process behind that looks like a thinking worker.
	defer r.stop(id)
	r.reportSession(ctx, id)

	events, cancel, err := r.subscribe(ctx, id)
	if err != nil {
		return nil, err
	}
	defer cancel()

	if err := r.send(ctx, id, prompt); err != nil {
		return nil, err
	}
	return r.awaitResult(ctx, events)
}

// spawn creates the wrapper session and returns its id.
func (r *wrapperRunner) spawn(ctx context.Context) (string, error) {
	options := spawnOptions{
		Model: r.config.Model.String(),
		Env:   r.config.Env,
		Mode:  "headless",
	}
	if r.config.WorkingDirectory != "" {
		workDir, err := r.config.WorkingDirectory.Resolve(ctx)
		if err != nil {
			return "", errors.Wrap(ctx, err, "resolve WorkingDirectory")
		}
		options.Cwd = workDir
	}
	if len(r.config.AllowedTools) > 0 {
		options.AllowedTools = []string(r.config.AllowedTools)
		// dontAsk refuses an unlisted tool; without the allowlist it would
		// refuse everything, and the wrapper's default bypassPermissions would
		// allow everything. The two travel together.
		options.PermissionMode = "dontAsk"
	}
	payload, err := json.Marshal(options)
	if err != nil {
		return "", errors.Wrap(ctx, err, "marshal spawn options")
	}
	resp, err := r.do(ctx, http.MethodPost, r.baseURL+wrapperSessionsPath, payload)
	if err != nil {
		return "", errors.Wrap(ctx, err, "spawn wrapper session")
	}
	defer resp.Body.Close()
	var session wrapperSession
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return "", errors.Wrap(ctx, err, "decode spawn response")
	}
	if session.ID == "" {
		return "", errors.New(ctx, "wrapper returned no session id")
	}
	return session.ID, nil
}

// send delivers the prompt as the session's turn.
func (r *wrapperRunner) send(ctx context.Context, id string, prompt string) error {
	payload, err := json.Marshal(map[string]string{"text": prompt})
	if err != nil {
		return errors.Wrap(ctx, err, "marshal message")
	}
	resp, err := r.do(ctx, http.MethodPost, r.sessionURL(id)+"/message", payload)
	if err != nil {
		return errors.Wrap(ctx, err, "send wrapper message")
	}
	defer resp.Body.Close()
	return nil
}

// stop ends the session's child. It runs on the failure path too, where the
// caller's context is often already cancelled, so it uses its own bounded
// background context and only reports what it could not do.
func (r *wrapperRunner) stop(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), wrapperStopGrace)
	defer cancel()
	resp, err := r.do(ctx, http.MethodDelete, r.sessionURL(id), nil)
	if err != nil {
		glog.Warningf("stop wrapper session %s failed: %v", id, err)
		return
	}
	_ = resp.Body.Close()
}

// reportSession logs the wrapper's own view of the session — its id, state and
// cwd — so a job's pod log carries the evidence that its Claude session is
// wrapper-hosted. The row is read from the collection, not the single-session
// route, because the collection is what proves the session is registered.
func (r *wrapperRunner) reportSession(ctx context.Context, id string) {
	resp, err := r.do(ctx, http.MethodGet, r.baseURL+wrapperSessionsPath, nil)
	if err != nil {
		glog.Warningf("read wrapper sessions failed: %v", err)
		return
	}
	defer resp.Body.Close()
	var sessions []wrapperSession
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		glog.Warningf("decode wrapper sessions failed: %v", err)
		return
	}
	for _, session := range sessions {
		if session.ID == id {
			glog.Infof(
				"claude-wrapper session %s state=%s cwd=%s (from GET %s)",
				session.ID, session.State, session.Cwd, wrapperSessionsPath,
			)
			return
		}
	}
	glog.Warningf("claude-wrapper session %s not present in GET %s", id, wrapperSessionsPath)
}

// subscribe opens the session's event stream. The returned channel closes when
// the stream ends; cancel must be called once the caller stops reading.
func (r *wrapperRunner) subscribe(
	ctx context.Context,
	id string,
) (<-chan claudeEvent, func(), error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, r.sessionURL(id)+"/events", nil,
	)
	if err != nil {
		return nil, nil, errors.Wrap(ctx, err, "build events request")
	}
	req.Header.Set("Accept", "text/event-stream")
	// The event stream outlives any fixed client timeout by design; a long turn
	// is silence, not a dead connection.
	//nolint:bodyclose // closed by streamEvents, which owns resp.Body from here
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return nil, nil, errors.Wrap(ctx, err, "open wrapper event stream")
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		return nil, nil, errors.Errorf(
			ctx, "open wrapper event stream: %s", wrapperError(resp),
		)
	}

	events := make(chan claudeEvent)
	done := make(chan struct{})
	go streamEvents(ctx, resp, events, done)
	cancel := func() {
		select {
		case <-done:
		default:
			close(done)
		}
	}
	return events, cancel, nil
}

// awaitResult reads events until the turn's terminal `result` event and turns
// it into a ClaudeResult. A stream that ends first is an error: a turn that
// produced no result did not succeed.
func (r *wrapperRunner) awaitResult(
	ctx context.Context,
	events <-chan claudeEvent,
) (*ClaudeResult, error) {
	var partial []byte
	var usage sessionUsage
	var sessionID string
	for {
		select {
		case <-ctx.Done():
			return nil, errors.Wrap(ctx, ctx.Err(), "wait for wrapper result")
		case event, open := <-events:
			if !open {
				return nil, errors.New(ctx, "wrapper event stream ended before the turn result")
			}
			if event.SessionID != "" {
				sessionID = event.SessionID
			}
			if event.Type == "result" {
				if len(event.Usage) > 0 {
					usage = parseUsage(event.Usage, event.NumTurns)
				}
				if event.Result == "" {
					return nil, errors.New(ctx, "wrapper result event carried no text")
				}
				return &ClaudeResult{
					Result:              event.Result,
					Partial:             string(partial),
					InputTokens:         usage.inputTokens,
					OutputTokens:        usage.outputTokens,
					CacheCreationTokens: usage.cacheCreationTokens,
					CacheReadTokens:     usage.cacheReadTokens,
					NumTurns:            usage.numTurns,
					SessionID:           sessionID,
				}, nil
			}
			partial = capturePartial(partial, event)
		}
	}
}

// do performs one JSON request and maps a non-2xx response to an error carrying
// the wrapper's own message.
func (r *wrapperRunner) do(
	ctx context.Context,
	method string,
	url string,
	payload []byte,
) (*http.Response, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, errors.Wrapf(ctx, err, "build %s %s request", method, url)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, errors.Wrapf(ctx, err, "%s %s failed", method, url)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		defer resp.Body.Close()
		return nil, errors.Errorf(ctx, "%s %s: %s", method, url, wrapperError(resp))
	}
	return resp, nil
}

// sessionURL is the per-session route prefix.
func (r *wrapperRunner) sessionURL(id string) string {
	return r.baseURL + wrapperSessionsPath + "/" + id
}

// wrapperError renders the wrapper's JSON error body as one string. A body that
// cannot be decoded falls back to the status line rather than hiding it.
func wrapperError(resp *http.Response) string {
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err == nil && body.Error.Message != "" {
		return fmt.Sprintf("%s: %s", body.Error.Code, body.Error.Message)
	}
	return resp.Status
}

// streamEvents owns the event stream's response for the life of the stream: it
// closes the body and the channel when the stream ends, so the caller never has
// to. The response is passed whole rather than as its body so the ownership of
// the body stays visible in one place.
func streamEvents(
	ctx context.Context,
	resp *http.Response,
	events chan<- claudeEvent,
	done <-chan struct{},
) {
	defer resp.Body.Close()
	defer close(events)
	scanEvents(ctx, resp.Body, events, done)
}

// scanEvents parses an SSE body into claudeEvent values. It recognises the two
// frame shapes the wrapper emits: `data: <json>` for an event and `event: end`
// for the stream's own terminator. Blank lines separate frames and are skipped.
func scanEvents(
	ctx context.Context,
	body io.Reader,
	events chan<- claudeEvent,
	done <-chan struct{},
) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		default:
		}
		line := scanner.Text()
		if line == "event: end" {
			return
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var event claudeEvent
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &event); err != nil {
			// A frame this runner cannot parse is not the turn's result; skip it
			// rather than failing a turn on one unreadable line.
			continue
		}
		select {
		case events <- event:
		case <-ctx.Done():
			return
		case <-done:
			return
		}
	}
}
