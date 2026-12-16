package export

// Fake Slack server for the integration tests. newFakeSlackServer serves one
// exportScenario (integration_fixture_test.go) over httptest: the Web API
// endpoints the exporter calls, plus the asset paths the scenario declares. It
// records a per-path request count (Count) and the asset paths in request order
// (AssetRequests) that the cases assert on, injects the scenario's APIFaults /
// AssetFaults ahead of the normal handlers, runs its BeforeAPI / BeforeAsset
// hooks on each request, and returns conversations.history
// unfiltered — the range narrowing is the client's job, so the tests exercise
// it against raw responses — on one page, or on pages of the scenario's
// HistoryPageSize. newFakeSlackHandler builds the same server without
// a socket, for a case that serves it over in-memory connections in a synctest
// bubble (integration_prefetch_test.go).
//
// This server is deliberately separate from the production demo server
// (internal/demo): fault injection and request counting are test-only concerns.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/kiyohara/slapex/internal/slack"
)

const integrationTestToken = "xoxb-integration-test-token"

type fakeSlackServer struct {
	t   *testing.T
	sc  *exportScenario
	mux *http.ServeMux
	// srv serves mux over a socket (newFakeSlackServer); nil when the case
	// serves it itself, which sets base and transport.
	srv       *httptest.Server
	base      string
	transport http.RoundTripper

	mu       sync.Mutex
	counts   map[string]int
	assets   []string // asset paths in request order
	requests []string // every request's requestName, in request order
}

func newFakeSlackServer(t *testing.T, sc *exportScenario) *fakeSlackServer {
	t.Helper()

	f := newFakeSlackHandler(t, sc)
	f.srv = httptest.NewServer(f.mux)
	f.base = f.srv.URL
	f.transport = f.srv.Client().Transport
	sc.replaceBaseURL(f.base)
	return f
}

// newFakeSlackHandler builds the server of sc without serving it: the case
// serves f.mux, sets f.base and f.transport, and replaces the base URL in sc.
func newFakeSlackHandler(t *testing.T, sc *exportScenario) *fakeSlackServer {
	t.Helper()

	f := &fakeSlackServer{
		t:      t,
		sc:     sc,
		counts: map[string]int{},
	}
	mux := http.NewServeMux()
	for path := range sc.Assets {
		mux.HandleFunc(path, f.handleAsset)
	}
	// Asset paths that only exist to inject a download failure (no body in
	// Assets) still need a handler so the fault response is served.
	for path := range sc.AssetFaults {
		if _, ok := sc.Assets[path]; !ok {
			mux.HandleFunc(path, f.handleAsset)
		}
	}
	for _, path := range []string{
		"/api/auth.test",
		"/api/team.info",
		"/api/conversations.list",
		"/api/conversations.history",
		"/api/conversations.replies",
		"/api/users.info",
		"/api/bots.info",
		"/api/emoji.list",
	} {
		mux.HandleFunc(path, f.handleAPI)
	}
	f.mux = mux
	return f
}

func (f *fakeSlackServer) URL() string { return f.base }

// Transport is the server's own transport, for the Slack client under test
// (slack.WithTransport). Every httptest.Server.Close closes the idle
// connections of http.DefaultTransport, and net/http returns a connection to
// the idle pool just before it hands over a response without a body (a 429 or
// 5xx fault here). A parallel test closing its server in between would turn a
// 429 into a broken connection, retried with backoff instead of its
// Retry-After (Issue #254, #192).
func (f *fakeSlackServer) Transport() http.RoundTripper { return f.transport }

func (f *fakeSlackServer) Close() {
	if f.srv != nil {
		f.srv.Close()
	}
}

func (f *fakeSlackServer) Count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.counts[path]
}

// Total is the number of requests the server recorded, on every path.
func (f *fakeSlackServer) Total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	total := 0
	for _, n := range f.counts {
		total += n
	}
	return total
}

// AssetRequests are the asset paths the server was asked for, in request
// order, one entry per request (retries included).
func (f *fakeSlackServer) AssetRequests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.assets)
}

// Requests are the requestName of every request the server got, in request
// order, retries included.
func (f *fakeSlackServer) Requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// requestName names a request by its path and, for a Web API call, the form
// value that says what it asks for: "/api/users.info?user=U01",
// "/api/conversations.replies?ts=...", "/api/conversations.history?latest=..."
// (none on the first page of an unbounded range). APIFaults keyed by it apply
// to that request only.
func requestName(r *http.Request) string {
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return r.URL.Path
	}
	for _, key := range []string{"user", "bot", "ts", "latest"} {
		if v := r.PostForm.Get(key); v != "" {
			return r.URL.Path + "?" + key + "=" + v
		}
	}
	return r.URL.Path
}

func (f *fakeSlackServer) handleAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if got := r.Header.Get("Authorization"); got != "Bearer "+integrationTestToken {
		http.Error(w, "missing auth", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	f.record(r)
	if f.sc.BeforeAPI != nil {
		f.sc.BeforeAPI(r)
	}
	key := requestName(r)
	if _, ok := f.sc.APIFaults[key]; !ok {
		key = r.URL.Path
	}
	if resp := f.nextFault(f.sc.APIFaults, key); resp != nil && f.writeFault(w, resp) {
		return
	}

	switch r.URL.Path {
	case "/api/auth.test":
		writeSlackOK(w, f.sc.Auth)
	case "/api/team.info":
		team := f.sc.TeamInfo
		if team == nil {
			team = &slack.TeamInfo{
				ID:     f.sc.Auth.TeamID,
				Name:   f.sc.Auth.Team,
				Domain: strings.TrimSuffix(hostOf(f.sc.Auth.URL), ".slack.com"),
				Icon:   slack.TeamIcon{ImageDefault: true},
			}
		}
		writeSlackOK(w, map[string]any{"team": team})
	case "/api/conversations.list":
		writeSlackOK(w, map[string]any{"channels": f.sc.Channels})
	case "/api/conversations.history":
		if got := r.PostForm.Get("channel"); !f.hasChannel(got) {
			writeSlackError(w, "channel_not_found")
			return
		}
		writeSlackOK(w, f.historyPage(r.PostForm.Get("cursor")))
	case "/api/conversations.replies":
		replies, ok := f.sc.Replies[r.PostForm.Get("ts")]
		if !ok {
			writeSlackError(w, "thread_not_found")
			return
		}
		writeSlackOK(w, map[string]any{"messages": replies})
	case "/api/users.info":
		user, ok := f.sc.Users[r.PostForm.Get("user")]
		if !ok {
			writeSlackError(w, "user_not_found")
			return
		}
		writeSlackOK(w, map[string]any{"user": user})
	case "/api/bots.info":
		bot, ok := f.sc.Bots[r.PostForm.Get("bot")]
		if !ok {
			writeSlackError(w, "bot_not_found")
			return
		}
		writeSlackOK(w, map[string]any{"bot": bot})
	case "/api/emoji.list":
		writeSlackOK(w, map[string]any{"emoji": f.sc.Emoji})
	default:
		http.NotFound(w, r)
	}
}

// historyPage is the conversations.history page that starts at cursor: every
// message, or, with HistoryPageSize, that many from the one the cursor
// names, with the cursor of the next page while messages remain.
func (f *fakeSlackServer) historyPage(cursor string) map[string]any {
	messages := f.sc.Messages
	size := f.sc.HistoryPageSize
	if size <= 0 {
		return map[string]any{"messages": messages}
	}
	start, _ := strconv.Atoi(cursor) // "" starts at the newest message
	end := min(start+size, len(messages))
	page := map[string]any{"messages": messages[start:end]}
	if end < len(messages) {
		page["response_metadata"] = map[string]any{"next_cursor": strconv.Itoa(end)}
	}
	return page
}

func (f *fakeSlackServer) hasChannel(id string) bool {
	return slices.ContainsFunc(f.sc.Channels, func(ch slack.Channel) bool {
		return ch.ID == id
	})
}

func (f *fakeSlackServer) handleAsset(w http.ResponseWriter, r *http.Request) {
	f.record(r)
	f.mu.Lock()
	f.assets = append(f.assets, r.URL.Path)
	f.mu.Unlock()
	if f.sc.BeforeAsset != nil {
		f.sc.BeforeAsset(r)
	}
	if resp := f.nextFault(f.sc.AssetFaults, r.URL.Path); resp != nil && f.writeFault(w, resp) {
		return
	}
	asset, ok := f.sc.Assets[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	if asset.RejectAuth && r.Header.Get("Authorization") != "" {
		http.Error(w, "unexpected auth header", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", asset.ContentType)
	fmt.Fprint(w, asset.Body)
}

func (f *fakeSlackServer) record(r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[r.URL.Path]++
	f.requests = append(f.requests, requestName(r))
}

// nextFault returns the fault response the endpoint (or, for faults keyed by
// requestName, the request) should emit for this call, or nil to fall through
// to the normal handler. transient responses are consumed first; once drained,
// the sticky response (if any) applies to every later call.
func (f *fakeSlackServer) nextFault(faults map[string]*endpointFault, key string) *faultResponse {
	if faults == nil {
		return nil
	}
	fault := faults[key]
	if fault == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(fault.transient) > 0 {
		resp := fault.transient[0]
		fault.transient = fault.transient[1:]
		return &resp
	}
	return fault.sticky
}

// writeFault emits resp and reports whether it handled the request. A 429 or
// 5xx status is written directly (with Retry-After for 429); httpStatus 0 with
// slackError yields an {"ok":false} body; dropConnection closes the connection
// without writing anything. Any other shape returns false so the caller runs
// the endpoint's normal handler.
func (f *fakeSlackServer) writeFault(w http.ResponseWriter, resp *faultResponse) bool {
	switch {
	case resp.dropConnection:
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			f.t.Errorf("drop connection: %v", err)
			return true
		}
		conn.Close()
		return true
	case resp.httpStatus == http.StatusTooManyRequests:
		if resp.retryAfterSec > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(resp.retryAfterSec))
		}
		w.WriteHeader(http.StatusTooManyRequests)
		return true
	case resp.httpStatus >= 500:
		w.WriteHeader(resp.httpStatus)
		return true
	case resp.slackError != "":
		writeSlackError(w, resp.slackError)
		return true
	default:
		return false
	}
}

func writeSlackOK(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	body := map[string]any{"ok": true}
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err == nil {
			for key, value := range fields {
				if key != "ok" {
					body[key] = value
				}
			}
		} else {
			body["payload"] = payload
		}
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeSlackError(w http.ResponseWriter, code string) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"ok":false,"error":%q}`, code)
}

// replaceBaseURL rewrites every "{{base}}" placeholder in the scenario's URLs
// to the fake server's URL once that URL is known.
func (sc *exportScenario) replaceBaseURL(baseURL string) {
	repl := func(s string) string {
		return strings.ReplaceAll(s, "{{base}}", baseURL)
	}
	for i := range sc.Messages {
		replaceMessageBaseURL(&sc.Messages[i], repl)
	}
	for threadTS, replies := range sc.Replies {
		for i := range replies {
			replaceMessageBaseURL(&replies[i], repl)
		}
		sc.Replies[threadTS] = replies
	}
	for id, u := range sc.Users {
		u.Profile.Image48 = repl(u.Profile.Image48)
		u.Profile.Image72 = repl(u.Profile.Image72)
		sc.Users[id] = u
	}
	for id, b := range sc.Bots {
		b.Icons.Image36 = repl(b.Icons.Image36)
		b.Icons.Image48 = repl(b.Icons.Image48)
		b.Icons.Image72 = repl(b.Icons.Image72)
		sc.Bots[id] = b
	}
	if sc.TeamInfo != nil {
		sc.TeamInfo.Icon.Image34 = repl(sc.TeamInfo.Icon.Image34)
		sc.TeamInfo.Icon.Image44 = repl(sc.TeamInfo.Icon.Image44)
		sc.TeamInfo.Icon.Image68 = repl(sc.TeamInfo.Icon.Image68)
		sc.TeamInfo.Icon.Image88 = repl(sc.TeamInfo.Icon.Image88)
		sc.TeamInfo.Icon.Image102 = repl(sc.TeamInfo.Icon.Image102)
		sc.TeamInfo.Icon.Image132 = repl(sc.TeamInfo.Icon.Image132)
		sc.TeamInfo.Icon.Image230 = repl(sc.TeamInfo.Icon.Image230)
	}
	for name, rawURL := range sc.Emoji {
		sc.Emoji[name] = repl(rawURL)
	}
}

func replaceMessageBaseURL(m *slack.Message, repl func(string) string) {
	if m.BotProfile != nil {
		m.BotProfile.Icons.Image36 = repl(m.BotProfile.Icons.Image36)
		m.BotProfile.Icons.Image48 = repl(m.BotProfile.Icons.Image48)
		m.BotProfile.Icons.Image72 = repl(m.BotProfile.Icons.Image72)
	}
	if m.MCPApp != nil {
		m.MCPApp.Icons.Image36 = repl(m.MCPApp.Icons.Image36)
		m.MCPApp.Icons.Image48 = repl(m.MCPApp.Icons.Image48)
		m.MCPApp.Icons.Image72 = repl(m.MCPApp.Icons.Image72)
	}
	for i := range m.Files {
		m.Files[i].URLPrivate = repl(m.Files[i].URLPrivate)
		m.Files[i].URLPrivateDownload = repl(m.Files[i].URLPrivateDownload)
		m.Files[i].Thumb360 = repl(m.Files[i].Thumb360)
		m.Files[i].Thumb480 = repl(m.Files[i].Thumb480)
		m.Files[i].Thumb160 = repl(m.Files[i].Thumb160)
		m.Files[i].Thumb64 = repl(m.Files[i].Thumb64)
	}
	for i := range m.Attachments {
		m.Attachments[i].ImageURL = repl(m.Attachments[i].ImageURL)
		m.Attachments[i].ThumbURL = repl(m.Attachments[i].ThumbURL)
		m.Attachments[i].ServiceIcon = repl(m.Attachments[i].ServiceIcon)
	}
}
