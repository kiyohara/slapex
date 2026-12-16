package export

// Integration rendering scenarios for v1-08 (Issue #22). Each case is an
// independent test that fills in baseScenario (integration_fixture_test.go),
// runs it through runExportScenario / renderingOptions
// (integration_harness_test.go) and asserts the end-to-end HTML / manifest
// output with the helpers in integration_assert_test.go. The expected
// behaviour is the confirmed display spec in doc/design/html-rendering.md and
// doc/design/output-format.md (subtypes, tombstone, size-limit replacement,
// 1000-reply cap, emoji).

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kiyohara/slapex/internal/emoji"
	"github.com/kiyohara/slapex/internal/slack"
)

// --- case 1: fenced code block with URL and multiple lines -------------------

func TestRunIntegrationFencedCodeBlock(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700000001.000000",
			User: "U01",
			// Slack stores auto-linked URLs as <...> even inside code blocks.
			Text: "Snippet:\n```\ncurl <https://example.com/api?id=42>\necho ok\n```\ndone",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, "<pre><code>")
	// URL kept as plain display text, multi-line content preserved (PR #14).
	mustContain(t, body, "curl https://example.com/api?id=42\necho ok")
	mustNotContain(t, body, `<a href="https://example.com/api?id=42"`)
}

func TestRunIntegrationHeaderMetadataIsCollapsed(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{Type: "message", TS: "1700000001.000000", User: "U01", Text: "Hello"},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<h1 class="export-title"><a class="title-link workspace-name" href="https://acme.example.slack.com/" target="_blank" rel="noopener noreferrer">Acme Workspace</a><a class="title-link channel-title" href="https://acme.example.slack.com/archives/C123" target="_blank" rel="noopener noreferrer"><span class="channel-hash">#</span>project-alpha</a></h1>`)
	mustContain(t, body, `<details class="export-meta">`)
	mustContain(t, body, `<summary>Export information</summary>`)
	mustContain(t, body, `<dt>Workspace</dt><dd>Acme Workspace (acme.example.slack.com, TACME123)</dd>`)
	mustContain(t, body, `<dt>Tool</dt><dd>slapex test</dd>`)
	mustNotContain(t, body, `<details class="export-meta" open>`)
	assertOrder(t, body, `<h1 class="export-title">`, `<footer class="export-footer">`, `<details class="export-meta">`, `<summary>Export information</summary>`, `<dl>`, `<dt>Workspace</dt>`, `<dt>Tool</dt>`, `<a class="footer-project-link"`)
}

// --- case 2: system rows render quietly and supplement missing actors --------

func TestRunIntegrationSystemRows(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Users["U03"] = testUser("U03", "set", "Set User", "set", "")
	sc.Users["U04"] = testUser("U04", "charlie", "Charlie Inviter", "Charlie", "")
	sc.Users["U05"] = testUser("U05", "dave", "Dave Purpose", "Dave", "")
	sc.Users["U06"] = testUser("U06", "erin", "Erin Topic", "Erin", "")
	sc.Messages = []slack.Message{
		{
			Type:    "message",
			Subtype: "channel_join",
			TS:      "1700000100.000000",
			User:    "U01",
			Inviter: "U04",
			Text:    "<@U01> has joined the channel",
		},
		{
			Type:    "message",
			Subtype: "channel_topic",
			TS:      "1700000200.000000",
			User:    "U02",
			Text:    "set the channel topic: Launch planning",
		},
		{
			Type:    "message",
			Subtype: "channel_purpose",
			TS:      "1700000300.000000",
			Text:    "set the channel purpose: Planning docs",
		},
		{
			Type:    "message",
			Subtype: "channel_name",
			TS:      "1700000400.000000",
			User:    "U03",
			Text:    "set the channel name: project-beta",
		},
		{
			Type:    "message",
			Subtype: "channel_purpose",
			TS:      "1700000500.000000",
			User:    "U05",
			Text:    "<@U05> set the channel purpose: Docs",
		},
		{
			Type:    "message",
			Subtype: "channel_topic",
			TS:      "1700000600.000000",
			User:    "U06",
			Text:    "@Erin set the channel topic: Roadmap",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<div class="system-message">`)
	mustContain(t, body, "has joined the channel")
	mustContain(t, body, `has joined the channel <span class="system-context">(invited by <span class="mention">@Charlie</span>)</span>`)
	mustContain(t, body, `<span class="mention">@Bob</span> set the channel topic: Launch planning`)
	mustContain(t, body, "set the channel purpose: Planning docs")
	mustContain(t, body, `<span class="mention">@set</span> set the channel name: project-beta`)
	mustContain(t, body, `<span class="mention">@Dave</span> set the channel purpose: Docs`)
	mustContain(t, body, "@Erin set the channel topic: Roadmap")
	if got := strings.Count(body, `<span class="mention">@Alice</span>`); got != 1 {
		t.Fatalf("@Alice mention count = %d, want 1 (channel_join must not get a duplicate actor prefix)", got)
	}
	if got := strings.Count(body, `<span class="mention">@Bob</span>`); got != 1 {
		t.Fatalf("@Bob mention count = %d, want 1 (channel_topic gets exactly one actor prefix)", got)
	}
	if got := strings.Count(body, `<span class="mention">@Charlie</span>`); got != 1 {
		t.Fatalf("@Charlie mention count = %d, want 1 (channel_join inviter gets exactly one context suffix)", got)
	}
	if got := strings.Count(body, `<span class="mention">@set</span>`); got != 1 {
		t.Fatalf("@set mention count = %d, want 1 (display name must not suppress actor prefix)", got)
	}
	if got := strings.Count(body, `<span class="mention">@Dave</span>`); got != 1 {
		t.Fatalf("@Dave mention count = %d, want 1 (text starting with the poster's mention must not get a duplicate actor prefix)", got)
	}
	if got := strings.Count(body, "@Erin"); got != 1 {
		t.Fatalf("@Erin count = %d, want 1 (text starting with @display name must not get a duplicate actor prefix)", got)
	}
	// System rows carry no avatar and are not rendered as full messages.
	mustNotContain(t, body, `<div class="message">`)
	mustNotContain(t, body, `class="avatar"`)
}

// --- case 3: tombstone parent placeholder with normal thread replies ---------

func TestRunIntegrationTombstoneParent(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000300.000000"
	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:       "message",
			Subtype:    "tombstone",
			TS:         parentTS,
			ThreadTS:   parentTS,
			ReplyCount: 2,
		},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			{Type: "message", TS: "1700000301.000000", ThreadTS: parentTS, User: "U02", Text: "First reply after deletion"},
			{Type: "message", TS: "1700000302.000000", ThreadTS: parentTS, User: "U01", Text: "Second reply still here"},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="author">(削除)</span>`)
	mustContain(t, body, "(削除されたメッセージ)")
	mustContain(t, body, `<details class="thread-group">`)
	mustContain(t, body, `<div class="thread">`)
	assertOrder(t, body,
		"(削除されたメッセージ)",
		"First reply after deletion",
		"Second reply still here",
	)
}

// --- case 4: unknown subtype (with / without text) ---------------------------

func TestRunIntegrationUnknownSubtype(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:    "message",
			Subtype: "huddle_thread", // unknown, but has text -> normal display
			TS:      "1700000401.000000",
			User:    "U01",
			Text:    "Huddle summary text",
		},
		{
			Type:    "message",
			Subtype: "some_unknown_event", // unknown, no text -> system row
			TS:      "1700000402.000000",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// With text: rendered as a normal message body.
	mustContain(t, body, `<div class="message-body">Huddle summary text</div>`)
	// Without text: quiet system row naming the subtype.
	mustContain(t, body, `<span class="system-body">(未対応のメッセージ種別: some_unknown_event)</span>`)
}

// --- case 5: me_message (italic) and bot_message display name ----------------

func TestRunIntegrationMeAndBotMessage(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:    "message",
			Subtype: "me_message",
			TS:      "1700000501.000000",
			User:    "U01",
			Text:    "waves hello",
		},
		{
			Type:       "message",
			Subtype:    "bot_message",
			TS:         "1700000502.000000",
			BotID:      "B001",
			Username:   "deploybot",
			BotProfile: botProfileName("Deploy Bot"),
			Text:       "Deployment finished",
		},
		{
			Type:     "message",
			Subtype:  "bot_message",
			TS:       "1700000503.000000",
			BotID:    "B002",
			Username: "Webhook",
			Text:     "Webhook event received",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// me_message renders italic.
	mustContain(t, body, `<div class="message-body me-message">waves hello</div>`)
	// bot_profile.name wins over username.
	mustContain(t, body, `<span class="author">Deploy Bot</span>`)
	mustNotContain(t, body, "deploybot")
	// username is used when there is no bot_profile.
	mustContain(t, body, `<span class="author">Webhook</span>`)
}

// --- case 5b: a mention only in unfurl text resolves through users.info ------

// TestRunIntegrationUnfurlTextMention pins Issue #205: a legacy attachment's
// text goes through render.Mrkdwn like the message body, so a label-less
// mention there shows the display name even when the user neither posts nor is
// mentioned in any body, on the timeline and inside a thread. The attachment
// title is plain text, so a mention-shaped title costs no users.info call.
func TestRunIntegrationUnfurlTextMention(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000552.000000"
	sc := baseScenario()
	sc.Users["U03"] = testUser("U03", "carol", "Carol Reviewer", "Carol", "")
	sc.Users["U04"] = testUser("U04", "dave", "Dave Oncall", "Dave", "")
	sc.Bots = map[string]slack.Bot{"B001": {ID: "B001", Name: "Alert Bot", AppID: "A001"}}
	sc.Messages = []slack.Message{
		// An app notification with an empty body: U03 appears only in the
		// attachment text.
		{
			Type: "message", Subtype: "bot_message", TS: "1700000551.000000", BotID: "B001",
			Attachments: []slack.Attachment{{Title: "Build failed <@U05>", Text: "Assigned to <@U03>"}},
		},
		{Type: "message", TS: parentTS, ThreadTS: parentTS, User: "U01", Text: "Handoff", ReplyCount: 1},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			// A shared message with an empty body: U04 appears only in the
			// attachment text.
			{
				Type: "message", TS: "1700000553.000000", ThreadTS: parentTS, User: "U01",
				Attachments: []slack.Attachment{{Text: "Escalated to <@U04>"}},
			},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<div class="unfurl-text">Assigned to <span class="mention">@Carol</span></div>`)
	mustContain(t, body, `<div class="unfurl-text">Escalated to <span class="mention">@Dave</span></div>`)
	mustNotContain(t, body, "@U03")
	mustNotContain(t, body, "@U04")
	// U01 posts and U03 / U04 are mentioned in attachment text. Bob (U02)
	// appears nowhere and U05 only in a title, so neither is looked up.
	assertEndpointCounts(t, got.Server, map[string]int{"/api/users.info": 3})
}

// --- case 5c: a mention only in unrendered text costs no users.info call -----

// TestRunIntegrationUnrenderedTextMention pins where the scan stops (Issue
// #205): mentions are collected only from the texts messageView renders
// through render.Mrkdwn. A system row renders its body but not its
// attachments, and a tombstone or a bodiless unknown subtype renders neither,
// so a user mentioned only there costs no users.info call.
func TestRunIntegrationUnrenderedTextMention(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Users["U03"] = testUser("U03", "carol", "Carol Reviewer", "Carol", "")
	sc.Messages = []slack.Message{
		{
			Type: "message", Subtype: "channel_topic", TS: "1700000561.000000", User: "U01",
			Text: "set the channel topic: Launch with <@U03>",
		},
		{
			Type: "message", Subtype: "pinned_item", TS: "1700000562.000000", User: "U01",
			Text:        "<@U01> pinned a message to this channel.",
			Attachments: []slack.Attachment{{Text: "Pinned note for <@U04>"}},
		},
		{
			Type: "message", Subtype: "tombstone", TS: "1700000563.000000",
			Text:        "Deleted note for <@U05>",
			Attachments: []slack.Attachment{{Text: "Deleted attachment for <@U06>"}},
		},
		{
			Type: "message", Subtype: "some_unknown_event", TS: "1700000564.000000",
			Attachments: []slack.Attachment{{Text: "Unknown event for <@U07>"}},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="mention">@Alice</span> set the channel topic: Launch with <span class="mention">@Carol</span>`)
	mustContain(t, body, `<span class="mention">@Alice</span> pinned a message to this channel.`)
	mustContain(t, body, "(削除されたメッセージ)")
	mustContain(t, body, "(未対応のメッセージ種別: some_unknown_event)")
	for _, text := range []string{"Pinned note for", "Deleted note for", "Deleted attachment for", "Unknown event for"} {
		mustNotContain(t, body, text)
	}
	mustNotContain(t, body, `class="unfurl"`)
	// U01 posts and U03 is mentioned in a system row body. U04 to U07 appear
	// only in texts that are not rendered, so none is looked up.
	assertEndpointCounts(t, got.Server, map[string]int{"/api/users.info": 2})
}

// --- case 5d: a mention with a label costs no users.info call ----------------

// TestRunIntegrationLabeledMention pins Issue #209: render.Mrkdwn shows a
// mention with a label (<@U…|label>) as the label and resolves only a
// label-less one, so a user mentioned only with labels costs no users.info
// call, no avatar download and no slack_api_cache.json entry, whether the
// label is in a body, a system row body, an attachment text or code. A user
// also mentioned without a label is still resolved for that mention.
func TestRunIntegrationLabeledMention(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000572.000000"
	sc := baseScenario()
	// Every user has an avatar, so an avatar saved for a user the page does
	// not show would leave a manifest entry.
	for _, u := range []slack.User{
		testUser("U01", "alice", "Alice Example", "Alice", "{{base}}/files/avatar-u01.png"),
		testUser("U02", "bob", "Bob Builder", "Bob", "{{base}}/files/avatar-u02.png"),
		testUser("U03", "carol", "Carol Reviewer", "Carol", "{{base}}/files/avatar-u03.png"),
		testUser("U04", "dave", "Dave Oncall", "Dave", "{{base}}/files/avatar-u04.png"),
		testUser("U05", "erin", "Erin Owner", "Erin", "{{base}}/files/avatar-u05.png"),
		testUser("U06", "frank", "Frank Runner", "Frank", "{{base}}/files/avatar-u06.png"),
	} {
		sc.Users[u.ID] = u
		sc.Assets["/files/avatar-"+strings.ToLower(u.ID)+".png"] = pngAsset("avatar " + u.ID)
	}
	sc.Messages = []slack.Message{
		// U03 appears only with a label, U02 also without one below.
		{Type: "message", TS: "1700000571.000000", User: "U01", Text: "Thanks <@U03|carol> and <@U02|bobby>"},
		{Type: "message", TS: parentTS, ThreadTS: parentTS, User: "U01", Text: "Over to <@U02>", ReplyCount: 1},
		// U05 appears only with a label, in a system row body.
		{
			Type: "message", Subtype: "channel_topic", TS: "1700000573.000000", User: "U01",
			Text: "set the channel topic: Owned by <@U05|erin>",
		},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			// U06 appears only with a label in inline code, U04 only with a
			// label in an attachment text.
			{
				Type: "message", TS: "1700000574.000000", ThreadTS: parentTS, User: "U01",
				Text:        "Paged with `notify <@U06|frank>`",
				Attachments: []slack.Attachment{{Text: "Escalated to <@U04|dave>"}},
			},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `Thanks <span class="mention">@carol</span> and <span class="mention">@bobby</span>`)
	mustContain(t, body, `Over to <span class="mention">@Bob</span>`)
	mustContain(t, body, `<span class="mention">@Alice</span> set the channel topic: Owned by <span class="mention">@erin</span>`)
	mustContain(t, body, "Paged with <code>notify @frank</code>")
	mustContain(t, body, `<div class="unfurl-text">Escalated to <span class="mention">@dave</span></div>`)
	for _, name := range []string{"@Carol", "@Dave", "@Erin", "@Frank"} {
		mustNotContain(t, body, name)
	}

	// U01 posts and U02 is mentioned without a label once. U03 to U06 appear
	// only with labels, so none is looked up, cached or given an avatar.
	assertEndpointCounts(t, got.Server, map[string]int{"/api/users.info": 2})
	var api struct {
		Users map[string]json.RawMessage `json:"users"`
	}
	readJSON(t, filepath.Join(got.OutputDir, ".cache/slack_api_cache.json"), &api)
	if ids := slices.Sorted(maps.Keys(api.Users)); !slices.Equal(ids, []string{"U01", "U02"}) {
		t.Fatalf("cached users = %v, want [U01 U02]", ids)
	}
	manifest := readManifestEntries(t, got.OutputDir)
	if _, ok := findManifest(manifest, func(e manifestEntryFull) bool {
		return e.Kind == "avatar" && e.Status == "saved" && strings.HasSuffix(e.SourceURL, "/files/avatar-u01.png")
	}); !ok {
		t.Fatalf("assets_manifest.json has no saved avatar for U01: %+v", manifest)
	}
	for _, id := range []string{"u03", "u04", "u05", "u06"} {
		path := "/files/avatar-" + id + ".png"
		if e, ok := findManifest(manifest, func(e manifestEntryFull) bool { return strings.HasSuffix(e.SourceURL, path) }); ok {
			t.Fatalf("assets_manifest.json has an entry for %s: %+v", path, e)
		}
		assertEndpointCounts(t, got.Server, map[string]int{path: 0})
	}
}

// --- case 5e: a poster the page never names costs no users.info call ---------

// TestRunIntegrationUnshownPoster pins Issue #251: posters and channel_join
// inviters are looked up only where messageView uses them. A tombstone and a
// bodiless unknown subtype show no user. A system row shows no avatar and
// names its poster only in the actor prefix of channel_topic /
// channel_purpose / channel_name, which a text starting with the poster's
// mention does without, and its inviter only in the invited-by suffix of
// channel_join. A user appearing only as the poster of a row that does not
// name them costs no users.info call, no avatar download and no
// slack_api_cache.json entry.
func TestRunIntegrationUnshownPoster(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000584.000000"
	sc := baseScenario()
	// Every user has an avatar, so an avatar saved for a user the page does
	// not show would leave a manifest entry.
	for _, u := range []slack.User{
		testUser("U01", "alice", "Alice Example", "Alice", "{{base}}/files/avatar-u01.png"),
		testUser("U02", "bob", "Bob Builder", "Bob", "{{base}}/files/avatar-u02.png"),
		testUser("U03", "carol", "Carol Reviewer", "Carol", "{{base}}/files/avatar-u03.png"),
		testUser("U04", "dave", "Dave Oncall", "Dave", "{{base}}/files/avatar-u04.png"),
		testUser("U05", "erin", "Erin Owner", "Erin", "{{base}}/files/avatar-u05.png"),
		testUser("U06", "frank", "Frank Runner", "Frank", "{{base}}/files/avatar-u06.png"),
		testUser("U07", "grace", "Grace Planner", "Grace", "{{base}}/files/avatar-u07.png"),
	} {
		sc.Users[u.ID] = u
		sc.Assets["/files/avatar-"+strings.ToLower(u.ID)+".png"] = pngAsset("avatar " + u.ID)
	}
	sc.Messages = []slack.Message{
		// U03 is named in the invited-by suffix, U02 in the actor prefix.
		{
			Type: "message", Subtype: "channel_join", TS: "1700000580.000000", User: "U01", Inviter: "U03",
			Text: "<@U01> has joined the channel",
		},
		{
			Type: "message", Subtype: "channel_topic", TS: "1700000581.000000", User: "U02",
			Text: "set the channel topic: Launch planning",
		},
		// Legacy texts naming their posters by a labeled mention need no
		// lookup of U06 or U07: a channel_join shows no actor prefix, and a
		// channel_purpose starting with the poster's mention gets none.
		{
			Type: "message", Subtype: "channel_join", TS: "1700000582.000000", User: "U06",
			Text: "<@U06|frank> has joined the channel",
		},
		{
			Type: "message", Subtype: "channel_purpose", TS: "1700000583.000000", User: "U07",
			Text: "<@U07|grace> set the channel purpose: Planning docs",
		},
		// U04 posted the deleted parent, U05 the bodiless unknown subtype.
		{
			Type: "message", Subtype: "tombstone", TS: parentTS, ThreadTS: parentTS, User: "U04",
			Text: "This message was deleted.", ReplyCount: 1,
		},
		{Type: "message", Subtype: "some_unknown_event", TS: "1700000586.000000", User: "U05"},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			{Type: "message", TS: "1700000585.000000", ThreadTS: parentTS, User: "U01", Text: "Reply after deletion"},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `has joined the channel <span class="system-context">(invited by <span class="mention">@Carol</span>)</span>`)
	mustContain(t, body, `<span class="mention">@Bob</span> set the channel topic: Launch planning`)
	mustContain(t, body, `<span class="system-body"><span class="mention">@frank</span> has joined the channel</span>`)
	mustContain(t, body, `<span class="system-body"><span class="mention">@grace</span> set the channel purpose: Planning docs</span>`)
	mustContain(t, body, "(削除されたメッセージ)")
	mustContain(t, body, "Reply after deletion")
	mustContain(t, body, "(未対応のメッセージ種別: some_unknown_event)")
	for _, name := range []string{"@Dave", "@Erin", "@Frank", "@Grace"} {
		mustNotContain(t, body, name)
	}

	// U01 posts and joins, U02 and U03 are named in system rows. U04 to U07
	// are posters of rows that do not name them, so none is looked up, cached
	// or given an avatar.
	assertEndpointCounts(t, got.Server, map[string]int{"/api/users.info": 3})
	var api struct {
		Users map[string]json.RawMessage `json:"users"`
	}
	readJSON(t, filepath.Join(got.OutputDir, ".cache/slack_api_cache.json"), &api)
	if ids := slices.Sorted(maps.Keys(api.Users)); !slices.Equal(ids, []string{"U01", "U02", "U03"}) {
		t.Fatalf("cached users = %v, want [U01 U02 U03]", ids)
	}
	manifest := readManifestEntries(t, got.OutputDir)
	if _, ok := findManifest(manifest, func(e manifestEntryFull) bool {
		return e.Kind == "avatar" && e.Status == "saved" && strings.HasSuffix(e.SourceURL, "/files/avatar-u01.png")
	}); !ok {
		t.Fatalf("assets_manifest.json has no saved avatar for U01: %+v", manifest)
	}
	for _, id := range []string{"u04", "u05", "u06", "u07"} {
		path := "/files/avatar-" + id + ".png"
		if e, ok := findManifest(manifest, func(e manifestEntryFull) bool { return strings.HasSuffix(e.SourceURL, path) }); ok {
			t.Fatalf("assets_manifest.json has an entry for %s: %+v", path, e)
		}
		assertEndpointCounts(t, got.Server, map[string]int{path: 0})
	}
}

// --- case 6: edited message shows the quiet (edited) marker ------------------

func TestRunIntegrationEditedMessage(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000601.000000"
	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:       "message",
			TS:         parentTS,
			ThreadTS:   parentTS,
			User:       "U01",
			Text:       "This line was edited",
			ReplyCount: 1,
			Edited:     editedAt("1700000605.000000"),
		},
		{
			Type: "message",
			TS:   "1700000602.000000",
			User: "U02",
			Text: "This line was not edited",
		},
		{
			Type:   "message",
			TS:     "1700000604.000000",
			User:   "U01",
			Edited: editedAt("1700000606.000000"),
			Attachments: []slack.Attachment{
				{ServiceName: "Example", Title: "Preview without body"},
			},
		},
		{
			Type:    "message",
			Subtype: "me_message",
			TS:      "1700000605.000000",
			User:    "U02",
			Text:    "waves edited",
			Edited:  editedAt("1700000608.000000"),
		},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			{
				Type:     "message",
				TS:       "1700000603.000000",
				ThreadTS: parentTS,
				User:     "U02",
				Text:     "Reply was edited",
				Edited:   editedAt("1700000607.000000"),
			},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `This line was edited <span class="edited">(edited)</span>`)
	mustContain(t, body, `Reply was edited <span class="edited">(edited)</span>`)
	mustContain(t, body, `<div class="message-body me-message">waves edited <span class="edited">(edited)</span></div>`)
	mustContain(t, body, `<span class="thread-label-count">1 message</span>`)
	mustNotContain(t, body, `Thread (1 message)`)
	mustNotContain(t, body, `1 messages`)
	mustContain(t, body, `<summary class="thread-label">`)
	mustContain(t, body, `<span class="thread-participants" aria-hidden="true">`)
	mustContain(t, body, `<span class="thread-participant-fallback">B</span>`)
	mustContain(t, body, `<details class="thread-group">`)
	mustNotContain(t, body, `<details class="thread-group" open>`)
	assertOrder(t, body, `Preview without body`, `<div class="edited edited-fallback">(edited)</div>`)
	mustNotContain(t, body, `</span><span class="edited">(edited)</span>`)
	if n := strings.Count(body, "(edited)"); n != 4 {
		t.Fatalf("(edited) marker count = %d, want 4", n)
	}
}

// --- case 6b: "Sent using <app>" footer renders under the body (Issue #303) --

func TestRunIntegrationSentUsingFooter(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			// The shape seen in a real export: an app posted on the user's
			// behalf, and Slack appended the Japanese footer to the text.
			Type: "message",
			TS:   "1700000651.000000",
			User: "U01",
			Text: "まとめを作りました。 *使用して送信されました* Cursor",
		},
		{
			Type:   "message",
			TS:     "1700000652.000000",
			User:   "U02",
			Text:   "status update\n*Sent using* <@U01>",
			Edited: editedAt("1700000653.000000"),
			Attachments: []slack.Attachment{
				{ServiceName: "Example", Title: "Preview after footer"},
			},
		},
		{
			Type: "message",
			TS:   "1700000654.000000",
			User: "U01",
			Text: "*Sent using* Cursor",
		},
		{
			Type: "message",
			TS:   "1700000655.000000",
			User: "U02",
			Text: "*Sent using* Cursor\nis not a footer here",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<div class="message-body">まとめを作りました。</div>`)
	mustContain(t, body, `<div class="message-footer"><strong>使用して送信されました</strong> Cursor</div>`)
	// The footer goes under the body and before attachments; (edited) stays
	// with the body, and a mention in the footer is resolved.
	assertOrder(t, body,
		`<div class="message-body">status update <span class="edited">(edited)</span></div>`,
		`<div class="message-footer"><strong>Sent using</strong> <span class="mention">@Alice</span></div>`,
		`Preview after footer`)
	// A text that is only the footer renders no empty body.
	assertOrder(t, body,
		`<span class="time" title="2023-11-14T22:24:14Z">`,
		`<div class="message-footer"><strong>Sent using</strong> Cursor</div>`)
	mustNotContain(t, body, `<div class="message-body"></div>`)
	// A label that does not end the text stays in the body.
	mustContain(t, body, `<div class="message-body"><strong>Sent using</strong> Cursor<br>is not a footer here</div>`)
	if n := strings.Count(body, `<div class="message-footer">`); n != 3 {
		t.Fatalf("message-footer count = %d, want 3", n)
	}
}

// --- case 6c: a post with mcp_app shows the "Sent with" chip (Issue #310) --

func TestRunIntegrationSentWithChip(t *testing.T) {
	t.Parallel()

	const appIcon = "mcp_app icon"
	attribution := func(mrkdwn string) []slack.Block {
		return []slack.Block{{
			Type:     "context",
			BlockID:  "mcp_attribution_footer",
			Elements: json.RawMessage(`[{"type":"mrkdwn","text":"` + mrkdwn + `","verbatim":false}]`),
		}}
	}

	sc := baseScenario()
	sc.Assets = map[string]fakeAsset{
		// The icon is a public asset: the fake server refuses it if the
		// token comes along.
		"/files/mcp-app.png": {ContentType: "image/png", Body: appIcon, RejectAuth: true},
		// Served if asked for, so a request for it would be counted.
		"/files/nameless.png": pngAsset("nameless icon"),
	}
	sc.AssetFaults = map[string]*endpointFault{
		"/files/missing.png": {sticky: &faultResponse{httpStatus: http.StatusNotFound}},
	}
	sc.Messages = []slack.Message{
		{
			// The shape of a newer post in the raw API response: mcp_app and
			// the attribution block that repeats the footer ending text.
			Type: "message",
			TS:   "1700000661.000000",
			User: "U01",
			Text: "まとめを作りました。 *使用して送信されました* Example Agent",
			MCPApp: &slack.MCPApp{ID: "A01", Name: "Example Agent", Icons: slack.BotIcons{
				Image48: "{{base}}/files/mcp-app.png", Image72: "{{base}}/files/mcp-app.png",
			}},
			Blocks: attribution("*使用して送信されました* Example Agent"),
		},
		{
			// The icon is missing: the app name stands in for it.
			Type:   "message",
			TS:     "1700000662.000000",
			User:   "U02",
			Text:   "status update\n*Sent using* Other Agent",
			MCPApp: &slack.MCPApp{ID: "A02", Name: "Other Agent", Icons: slack.BotIcons{Image72: "{{base}}/files/missing.png"}},
			Blocks: attribution("*Sent using* Other Agent"),
		},
		{
			// An mcp_app without a name shows no chip: the footer stays under
			// the body, and the icon is not saved.
			Type:   "message",
			TS:     "1700000664.000000",
			User:   "U02",
			Text:   "nameless *Sent using* Nameless Agent",
			MCPApp: &slack.MCPApp{ID: "A03", Icons: slack.BotIcons{Image72: "{{base}}/files/nameless.png"}},
			Blocks: attribution("*Sent using* Nameless Agent"),
		},
		{
			// An older post has no mcp_app: the footer stays under the body,
			// found through the block even in a locale the regexp does not
			// know.
			Type:   "message",
			TS:     "1700000663.000000",
			User:   "U01",
			Text:   "compte rendu *Envoyé avec* Example Agent",
			Blocks: attribution("*Envoyé avec* Example Agent"),
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// The chip sits between the author and the time and shows the icon, with
	// the app name as its text alternative; the body loses the footer.
	assertOrder(t, body,
		`<span class="author">Alice</span><span class="badge-sent-with has-icon" title="Sent with Example Agent"><span class="sent-with-label">Sent with</span><img class="sent-with-icon" src="`+savedAvatarPath(appIcon)+`" alt="Example Agent"></span>`,
		`<span class="time" title="2023-11-14T22:24:21Z">`,
		`<div class="message-body">まとめを作りました。</div>`)
	assertOrder(t, body,
		`<span class="author">Bob</span><span class="badge-sent-with" title="Sent with Other Agent">Sent with <span class="sent-with-app">Other Agent</span></span>`,
		`<div class="message-body">status update</div>`)
	assertOrder(t, body,
		`<div class="message-body">compte rendu</div>`,
		`<div class="message-footer"><strong>Envoyé avec</strong> Example Agent</div>`)
	assertOrder(t, body,
		`<div class="message-body">nameless</div>`,
		`<div class="message-footer"><strong>Sent using</strong> Nameless Agent</div>`)
	assertEndpointCounts(t, got.Server, map[string]int{"/files/nameless.png": 0})
	if got.Server.Count("/files/missing.png") == 0 {
		t.Fatal("the missing icon of a named mcp_app was never asked for")
	}
	mustNotContain(t, body, `Sent using</strong> Other Agent`)
	mustNotContain(t, body, `使用して送信されました</strong> Example Agent`)
	if n := strings.Count(body, `<span class="badge-sent-with`); n != 2 {
		t.Fatalf("badge-sent-with count = %d, want 2", n)
	}
	if n := strings.Count(body, `<div class="message-footer">`); n != 2 {
		t.Fatalf("message-footer count = %d, want 2", n)
	}
}

// --- case 7: thread_broadcast appears in timeline and inside the thread ------

func TestRunIntegrationThreadBroadcast(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000700.000000"
	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:       "message",
			TS:         parentTS,
			ThreadTS:   parentTS,
			User:       "U01",
			Text:       "Parent post",
			ReplyCount: 2,
		},
		{
			// A broadcast reply also surfaces on the channel timeline.
			Type:     "message",
			Subtype:  "thread_broadcast",
			TS:       "1700000702.000000",
			ThreadTS: parentTS,
			User:     "U02",
			Text:     "Broadcast to channel",
		},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			{Type: "message", TS: "1700000701.000000", ThreadTS: parentTS, User: "U01", Text: "Normal reply"},
			{Type: "message", Subtype: "thread_broadcast", TS: "1700000702.000000", ThreadTS: parentTS, User: "U02", Text: "Broadcast to channel"},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// The broadcast renders twice: once as a thread reply and once as a
	// standalone timeline message. (Threads render inline under the parent, so
	// the timeline copy — whose ts is later than the parent's — lands after the
	// thread block rather than before it.)
	if n := strings.Count(body, "Broadcast to channel"); n != 2 {
		t.Fatalf("broadcast text count = %d, want 2 (timeline + thread)", n)
	}
	if n := strings.Count(body, `<div class="thread">`); n != 1 {
		t.Fatalf("thread block count = %d, want 1", n)
	}
	mustContain(t, body, `<span class="thread-label-count">2 messages</span>`)
	assertThreadGroupOutsideParentMessage(t, body, "Parent post")
	// One copy is inside the thread, after the non-broadcast reply.
	assertOrder(t, body, `<div class="thread">`, "Normal reply", "Broadcast to channel")
}

func assertThreadGroupOutsideParentMessage(t *testing.T, body, parentText string) {
	t.Helper()

	parentMarker := `<div class="message-body">` + parentText + `</div>`
	parentIdx := strings.Index(body, parentMarker)
	if parentIdx < 0 {
		t.Fatalf("missing parent message body %q", parentText)
	}
	afterParent := body[parentIdx+len(parentMarker):]
	threadIdx := strings.Index(afterParent, `<details class="thread-group">`)
	if threadIdx < 0 {
		t.Fatalf("missing thread group after parent message body %q", parentText)
	}
	if closes := strings.Count(afterParent[:threadIdx], "</div>"); closes < 2 {
		t.Fatalf("thread group is still nested in the parent message: closing div count before thread group = %d, want at least 2", closes)
	}
}

// --- case 8: date divider inserted when the day changes ----------------------

func TestRunIntegrationDateDividers(t *testing.T) {
	t.Parallel()

	// Three days apart so the two messages land on different calendar dates in
	// any timezone; expected dates are derived from tsTime to stay TZ-robust.
	const ts1 = "1700000000.000000"
	const ts2 = "1700259200.000000"
	date1 := tsTime(ts1).Format("2006-01-02")
	date2 := tsTime(ts2).Format("2006-01-02")
	if date1 == date2 {
		t.Fatalf("test setup: expected distinct dates, got %s twice", date1)
	}

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{Type: "message", TS: ts1, User: "U01", Text: "Day one message"},
		{Type: "message", TS: ts2, User: "U02", Text: "Day two message"},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	div1 := fmt.Sprintf(`<div class="date-divider"><span>%s</span></div>`, date1)
	div2 := fmt.Sprintf(`<div class="date-divider"><span>%s</span></div>`, date2)
	assertOrder(t, body, div1, "Day one message", div2, "Day two message")
}

// --- case 9: <!date^...> fallback string is shown in the body ----------------

func TestRunIntegrationDateTokenFallback(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700000800.000000",
			User: "U01",
			Text: "Meeting on <!date^1700000000^{date_short}|Nov 14, 2023> at noon",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, "Meeting on Nov 14, 2023 at noon")
	mustNotContain(t, body, "date^")
}

// --- case 10a: oversize non-image attachment is replaced + manifest skip -----

func TestRunIntegrationOversizeAttachment(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700000900.000000",
			User: "U01",
			Text: "Here is the archive",
			Files: []slack.File{
				{
					ID:                 "F-ZIP",
					Name:               "big-archive.zip",
					Mimetype:           "application/zip",
					Size:               5000,
					URLPrivateDownload: "{{base}}/files/big-archive.zip",
				},
			},
		},
	}
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	// Replacement message includes file name (link text), Slack file ID,
	// original size and the limit (output-format.md). Asserting the file ID
	// keeps the display honest if it is ever dropped.
	mustContain(t, body, `<span class="file-link unavailable">📄 big-archive.zip</span>`)
	mustContain(t, body, "サイズオーバーのため保存されませんでした。(file ID: F-ZIP, 5000B, 上限 100B)")

	entry, ok := findManifest(readManifestEntries(t, got.OutputDir), func(e manifestEntryFull) bool {
		return e.Kind == "attachment" && e.FileID == "F-ZIP"
	})
	if !ok {
		t.Fatalf("manifest missing attachment entry for F-ZIP")
	}
	if entry.Status != "skipped_size" {
		t.Fatalf("attachment status = %q, want skipped_size", entry.Status)
	}
	if entry.OriginalName != "big-archive.zip" || entry.SizeBytes != 5000 {
		t.Fatalf("attachment manifest = %+v, want big-archive.zip / 5000", entry)
	}
	// A file the pre-check keeps out is the limit working as configured: the
	// counts report it, and no warning line does (output-format.md).
	assertWarnings(t, got.Logs)
}

// --- case 10b: oversize image original keeps thumbnail + note ----------------

func TestRunIntegrationOversizeImageOriginal(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001000.000000",
			User: "U01",
			Text: "Big screenshot",
			Files: []slack.File{
				{
					ID:                 "F-BIGIMG",
					Name:               "huge-photo.png",
					Mimetype:           "image/png",
					Size:               5000,
					URLPrivateDownload: "{{base}}/files/huge-original.png",
					Thumb360:           "{{base}}/files/huge-thumb.png",
				},
			},
		},
	}
	// Only the thumbnail is fetchable; the original exceeds the limit and is
	// never downloaded.
	sc.Assets["/files/huge-thumb.png"] = fakeAsset{ContentType: "image/png", Body: "huge-thumb"}
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	// Thumbnail still shown, original-not-saved note present, no original link.
	mustContain(t, body, `<img class="upload-thumb"`)
	mustContain(t, body, "original はサイズ上限超過のため保存されませんでした。(huge-photo.png: 5000B, 上限 100B)")
	mustNotContain(t, body, "assets/uploads/originals/")

	entries := readManifestEntries(t, got.OutputDir)
	orig, ok := findManifest(entries, func(e manifestEntryFull) bool {
		return e.Kind == "upload_original" && e.FileID == "F-BIGIMG"
	})
	if !ok || orig.Status != "skipped_size" {
		t.Fatalf("upload_original entry = %+v (ok=%v), want skipped_size", orig, ok)
	}
	if _, ok := findManifest(entries, func(e manifestEntryFull) bool {
		return e.Kind == "upload_thumb" && e.Status == "saved"
	}); !ok {
		t.Fatalf("manifest missing saved upload_thumb entry: %+v", entries)
	}
	assertWarnings(t, got.Logs)
}

// --- case 10c: size limit hit during the download reads as a size skip -------

// Slack's file.size can be absent or smaller than the real file, so the
// messageViewBuilder pre-check lets the file through and the download itself
// stops at the limit. The HTML must then show the pre-check's replacement, not
// "取得に失敗しました。", so it agrees with the manifest (skipped_size) and the
// summary (skipped by size limit). The real size is unknown, so only the limit
// shows. The file is posted twice: the second post reuses the first download's
// outcome without recording anything new, and must read the same (Issue #203).
// The warning line calls it a size skip too, not a failure, once for the file
// (Issue #250).
func TestRunIntegrationOversizeAttachmentAtDownload(t *testing.T) {
	t.Parallel()

	file := slack.File{
		ID:                 "F-BIG",
		Name:               "report.pdf",
		Mimetype:           "application/pdf",
		Size:               50, // understates the real 200 bytes, so the pre-check passes
		URLPrivateDownload: "{{base}}/files/report.pdf",
	}
	sc := baseScenario()
	sc.Messages = []slack.Message{
		{Type: "message", TS: "1700000950.000000", User: "U01", Text: "Report", Files: []slack.File{file}},
		{Type: "message", TS: "1700000951.000000", User: "U02", Text: "Same report again", Files: []slack.File{file}},
	}
	sc.Assets["/files/report.pdf"] = fakeAsset{ContentType: "application/pdf", Body: strings.Repeat("x", 200)}
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	const row = `<span class="file-link unavailable">📄 report.pdf</span>` +
		`<div class="asset-note">サイズオーバーのため保存されませんでした。(file ID: F-BIG, 上限 100B)</div>`
	if n := strings.Count(body, row); n != 2 {
		t.Fatalf("size-limit replacement count = %d, want 2 (both posts)", n)
	}
	mustNotContain(t, body, "取得に失敗しました。")

	entries := readManifestEntries(t, got.OutputDir)
	var matched []manifestEntryFull
	for _, e := range entries {
		if e.FileID == "F-BIG" {
			matched = append(matched, e)
		}
	}
	if len(matched) != 1 || matched[0].Kind != "attachment" || matched[0].Status != "skipped_size" {
		t.Fatalf("F-BIG manifest entries = %+v, want one attachment entry with status skipped_size", matched)
	}
	assertWarnings(t, got.Logs, "WARN: asset skipped by size limit (attachment): download exceeds size limit")
	const counts = "0 saved, 1 skipped by size limit, 0 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
}

// --- case 10d: an original over the limit at download keeps its thumbnail ----

func TestRunIntegrationOversizeImageOriginalAtDownload(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001050.000000",
			User: "U01",
			Text: "Another big screenshot",
			Files: []slack.File{
				{
					ID:                 "F-DLIMG",
					Name:               "photo.png",
					Mimetype:           "image/png",
					Size:               0, // absent, so the pre-check passes
					URLPrivateDownload: "{{base}}/files/photo-original.png",
					Thumb360:           "{{base}}/files/photo-thumb.png",
				},
			},
		},
	}
	sc.Assets["/files/photo-original.png"] = fakeAsset{ContentType: "image/png", Body: strings.Repeat("x", 200)}
	sc.Assets["/files/photo-thumb.png"] = fakeAsset{ContentType: "image/png", Body: "photo-thumb"}
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	// Same note as the pre-check (case 10b) under the kept thumbnail, without
	// the unknown size.
	mustContain(t, body, `<img class="upload-thumb"`)
	mustContain(t, body, "original はサイズ上限超過のため保存されませんでした。(photo.png, 上限 100B)")
	mustNotContain(t, body, "original の取得に失敗しました。")
	mustNotContain(t, body, "assets/uploads/originals/")

	orig, ok := findManifest(readManifestEntries(t, got.OutputDir), func(e manifestEntryFull) bool {
		return e.Kind == "upload_original" && e.FileID == "F-DLIMG"
	})
	if !ok || orig.Status != "skipped_size" {
		t.Fatalf("upload_original entry = %+v (ok=%v), want skipped_size", orig, ok)
	}
	assertWarnings(t, got.Logs, "WARN: asset skipped by size limit (upload_original): download exceeds size limit")
	const counts = "1 saved, 1 skipped by size limit, 0 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
}

// --- case 10e: an oversize image with no thumbnail keeps size and limit ------

// With no thumbnail to keep a note under, an image falls back to the file row
// (html-rendering.md). An original over the limit must still say so there with
// its size and the limit — found by the pre-check or during the download —
// while only a real failure reads "画像の取得に失敗しました。" (Issue #203).
// The warning lines split the same way (Issue #250): the download stopped at
// the limit warns as a size skip and the real failure as a failure, while the
// pre-checked file, kept out as the limit is configured to, warns of nothing.
// The Assets line and the Done summary count all three.
func TestRunIntegrationOversizeImageWithoutThumbnail(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001060.000000",
			User: "U01",
			Text: "Images without thumbnails",
			Files: []slack.File{
				{
					ID:                 "F-PRE",
					Name:               "pre-check.png",
					Mimetype:           "image/png",
					Size:               5000,
					URLPrivateDownload: "{{base}}/files/pre-check.png",
				},
				{
					ID:                 "F-DL",
					Name:               "at-download.png",
					Mimetype:           "image/png",
					Size:               50, // understates the real 200 bytes
					URLPrivateDownload: "{{base}}/files/at-download.png",
				},
				{
					ID:                 "F-GONE",
					Name:               "gone.png",
					Mimetype:           "image/png",
					Size:               50,
					URLPrivateDownload: "{{base}}/files/gone.png", // not served -> 404
				},
			},
		},
	}
	sc.Assets["/files/at-download.png"] = fakeAsset{ContentType: "image/png", Body: strings.Repeat("x", 200)}
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="file-link unavailable">📄 pre-check.png</span>`+
		`<div class="asset-note">サイズオーバーのため保存されませんでした。(file ID: F-PRE, 5000B, 上限 100B)</div>`)
	mustContain(t, body, `<span class="file-link unavailable">📄 at-download.png</span>`+
		`<div class="asset-note">サイズオーバーのため保存されませんでした。(file ID: F-DL, 上限 100B)</div>`)
	mustContain(t, body, `<span class="file-link unavailable">📄 gone.png</span>`+
		`<div class="asset-note">画像の取得に失敗しました。</div>`)
	if n := strings.Count(body, "画像の取得に失敗しました。"); n != 1 {
		t.Fatalf("image failure note count = %d, want 1 (only the real failure)", n)
	}

	entries := readManifestEntries(t, got.OutputDir)
	for id, want := range map[string]string{"F-PRE": "skipped_size", "F-DL": "skipped_size", "F-GONE": "failed"} {
		e, ok := findManifest(entries, func(e manifestEntryFull) bool {
			return e.Kind == "upload_original" && e.FileID == id
		})
		if !ok || e.Status != want {
			t.Fatalf("upload_original entry for %s = %+v (ok=%v), want status %s", id, e, ok, want)
		}
	}
	assertWarnings(t, got.Logs,
		"WARN: asset skipped by size limit (upload_original): download exceeds size limit",
		"WARN: asset failed (upload_original): unexpected HTTP 404",
	)
	const counts = "0 saved, 2 skipped by size limit, 1 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
}

// --- case 10f: oversize files shown twice are recorded once ------------------

// A thread_broadcast renders on the timeline and again in its thread, so the
// pre-check meets each of its files twice. Both places show the size-limit
// replacement, while the manifest keeps one entry per source URL (cache.md)
// and the Assets line, the Done summary and metadata.json count each file
// once, as they already did for the thumbnail Save downloaded (Issue #249).
func TestRunIntegrationOversizeFilesInBroadcastRecordedOnce(t *testing.T) {
	t.Parallel()

	const parentTS = "1700001070.000000"
	parent := slack.Message{Type: "message", TS: parentTS, ThreadTS: parentTS, User: "U01", Text: "Parent post", ReplyCount: 1}
	broadcast := slack.Message{
		Type:     "message",
		Subtype:  "thread_broadcast",
		TS:       "1700001071.000000",
		ThreadTS: parentTS,
		User:     "U02",
		Text:     "Broadcast with big files",
		Files: []slack.File{
			{
				ID:                 "F-BIGZIP",
				Name:               "big-archive.zip",
				Mimetype:           "application/zip",
				Size:               5000,
				URLPrivateDownload: "{{base}}/files/big-archive.zip",
			},
			{
				ID:                 "F-BIGIMG",
				Name:               "huge-photo.png",
				Mimetype:           "image/png",
				Size:               5000,
				URLPrivateDownload: "{{base}}/files/huge-original.png",
				Thumb360:           "{{base}}/files/huge-thumb.png",
			},
		},
	}
	sc := baseScenario()
	sc.Messages = []slack.Message{parent, broadcast}
	sc.Replies = map[string][]slack.Message{parentTS: {parent, broadcast}}
	sc.Assets["/files/huge-thumb.png"] = pngAsset("huge-thumb")
	// Served, but must not be requested: the fake server counts requests only
	// for the paths it serves.
	sc.Assets["/files/big-archive.zip"] = fakeAsset{ContentType: "application/zip", Body: "big-archive"}
	sc.Assets["/files/huge-original.png"] = pngAsset("huge-original")
	opts := renderingOptions(t)
	opts.MaxAttachBytes = 100

	got := runExportScenario(t, sc, opts)
	body := readIndexHTML(t, got.OutputDir)

	// Each replacement shows once in the thread and once on the timeline,
	// whose copy of the broadcast lands after the thread block (case 7).
	threadStart := strings.Index(body, `<details class="thread-group">`)
	if threadStart < 0 {
		t.Fatalf("index.html has no thread group")
	}
	threadEnd := strings.Index(body[threadStart:], `</details>`)
	if threadEnd < 0 {
		t.Fatalf("index.html does not close the thread group")
	}
	threadEnd += threadStart
	thread, timeline := body[threadStart:threadEnd], body[:threadStart]+body[threadEnd:]
	for _, note := range []string{
		`<span class="file-link unavailable">📄 big-archive.zip</span>` +
			`<div class="asset-note">サイズオーバーのため保存されませんでした。(file ID: F-BIGZIP, 5000B, 上限 100B)</div>`,
		`<div class="asset-note">original はサイズ上限超過のため保存されませんでした。(huge-photo.png: 5000B, 上限 100B)</div>`,
	} {
		if n := strings.Count(thread, note); n != 1 {
			t.Fatalf("replacement %q shows %d times in the thread, want 1", note, n)
		}
		if n := strings.Count(timeline, note); n != 1 {
			t.Fatalf("replacement %q shows %d times on the timeline, want 1", note, n)
		}
	}
	// The pre-check kept both files out: neither was requested.
	for _, path := range []string{"/files/big-archive.zip", "/files/huge-original.png"} {
		if n := got.Server.Count(path); n != 0 {
			t.Fatalf("%s requested %d times, want 0", path, n)
		}
	}

	// One entry per source URL: the two size skips and the thumbnail.
	entries := readManifestEntries(t, got.OutputDir)
	if len(entries) != 3 {
		t.Fatalf("manifest entries = %+v, want 3 (two size skips and the thumbnail)", entries)
	}
	for _, want := range []struct{ kind, fileID, status string }{
		{"attachment", "F-BIGZIP", "skipped_size"},
		{"upload_original", "F-BIGIMG", "skipped_size"},
		{"upload_thumb", "F-BIGIMG", "saved"},
	} {
		if _, ok := findManifest(entries, func(e manifestEntryFull) bool {
			return e.Kind == want.kind && e.FileID == want.fileID && e.Status == want.status
		}); !ok {
			t.Fatalf("manifest has no %s entry for %s with status %s: %+v", want.kind, want.fileID, want.status, entries)
		}
	}

	// The Assets line and the Done summary print the same counts, so each is
	// matched as a whole line. Met twice, the pre-check still warns of nothing.
	const counts = "1 saved, 2 skipped by size limit, 0 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
	assertWarnings(t, got.Logs)
	var metadata struct {
		Counts struct {
			AssetsSaved   int `json:"assets_saved"`
			AssetsSkipped int `json:"assets_skipped"`
			AssetsFailed  int `json:"assets_failed"`
		} `json:"counts"`
	}
	readJSON(t, filepath.Join(got.OutputDir, ".cache/metadata.json"), &metadata)
	if c := metadata.Counts; c.AssetsSaved != 1 || c.AssetsSkipped != 2 || c.AssetsFailed != 0 {
		t.Fatalf("metadata.json asset counts = %+v, want 1 saved / 2 skipped / 0 failed", c)
	}
}

// --- case 11: asset download failure (404) is partial, export still succeeds -

func TestRunIntegrationAssetDownloadFailure(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001100.000000",
			User: "U01",
			Text: "Report attached",
			Files: []slack.File{
				{
					ID:                 "F-404",
					Name:               "report.pdf",
					Mimetype:           "application/pdf",
					Size:               50, // under the limit: failure is the 404, not the size
					URLPrivateDownload: "{{base}}/files/missing-report.pdf",
				},
			},
		},
	}
	// The download URL is intentionally not registered as an asset -> 404.

	// runExportScenario fatals if Run returns an error, so reaching the
	// assertions proves the export as a whole succeeded despite the failure.
	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="file-link unavailable">📄 report.pdf</span>`)
	mustContain(t, body, "取得に失敗しました。")

	entry, ok := findManifest(readManifestEntries(t, got.OutputDir), func(e manifestEntryFull) bool {
		return e.Kind == "attachment" && e.FileID == "F-404"
	})
	if !ok || entry.Status != "failed" {
		t.Fatalf("attachment entry = %+v (ok=%v), want status failed", entry, ok)
	}
	assertWarnings(t, got.Logs, "WARN: asset failed (attachment): unexpected HTTP 404")
}

// --- case 11b: a file slapex does not download says why ----------------------

// Each file with nothing to download reads for what it is (Issue #204): an
// external file names its service, a deleted file and a file hidden by a Free
// plan limit (Slack redacts it to id and mode) get their placeholders, and any
// other file without a URL, an image without a thumbnail among them, reads as
// a file that cannot be fetched rather than an external one or a failure.
// None of them is requested or recorded in the manifest.
func TestRunIntegrationFilesNotDownloaded(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001150.000000",
			User: "U01",
			Text: "Files with nothing to download",
			Files: []slack.File{
				{
					ID:         "F-EXT",
					Name:       "roadmap.gdoc",
					Mimetype:   "application/vnd.google-apps.document",
					Mode:       "external",
					IsExternal: true,
					URLPrivate: "{{base}}/files/roadmap.gdoc", // served, but must not be requested
				},
				{ID: "F-DEL", Mode: "tombstone"},
				{ID: "F-HIDDEN", Mode: "hidden_by_limit"},
				// Over the 1MB limit, yet with no URL the limit keeps nothing
				// out: no size note, no skipped_size entry.
				{ID: "F-NOURL", Name: "notes.txt", Mimetype: "text/plain", Size: 2 << 20},
				{ID: "F-NOURLIMG", Name: "photo.png", Mimetype: "image/png", Size: 2 << 20},
				{ID: "F-BARE"}, // no name either: the file ID stands in for it
			},
		},
	}
	sc.Assets["/files/roadmap.gdoc"] = fakeAsset{ContentType: "application/octet-stream", Body: "roadmap"}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	const unavailable = `</span><div class="asset-note">(取得できないファイルのため保存対象外)</div>`
	for _, row := range []string{
		`<span class="file-link unavailable">📄 roadmap.gdoc</span><div class="asset-note">(外部サービス連携のファイルのため保存対象外)</div>`,
		`<span class="file-link unavailable">📄 (削除されたファイル)</span>`,
		`<span class="file-link unavailable">📄 (プランの制限により参照できないファイル)</span>`,
		`<span class="file-link unavailable">📄 notes.txt` + unavailable,
		`<span class="file-link unavailable">📄 photo.png` + unavailable,
		`<span class="file-link unavailable">📄 F-BARE` + unavailable,
	} {
		mustContain(t, body, row)
	}
	if n := strings.Count(body, "外部サービス連携"); n != 1 {
		t.Fatalf("external note count = %d, want 1 (only the external file)", n)
	}
	mustNotContain(t, body, "F-HIDDEN")
	mustNotContain(t, body, "取得に失敗しました。")

	if n := got.Server.Count("/files/roadmap.gdoc"); n != 0 {
		t.Fatalf("external file requested %d times, want 0", n)
	}
	if e, ok := findManifest(readManifestEntries(t, got.OutputDir), func(e manifestEntryFull) bool {
		return e.FileID != ""
	}); ok {
		t.Fatalf("manifest records %+v, want no entry for a file that is not downloaded", e)
	}
	const counts = "0 saved, 0 skipped by size limit, 0 failed"
	assertAssetsPhaseLine(t, got.Logs, "OK: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
	assertWarnings(t, got.Logs)
}

// --- case 11c: an external image keeps its thumbnail, never its original -----

// The url_private / url_private_download of an external file point at the
// external service, not at Slack, so downloading them saves whatever page the
// service returns as the original (Issue #246). An external image downloads
// neither, with or without a thumbnail: a thumbnail is saved and shown like any
// other, but opens nothing and notes that the original is not saved; the size
// limit has no original to keep out; a thumbnail that fails reads as the
// failure it is, with no original fetched in its place; and an image with no
// thumbnail keeps its placeholder.
func TestRunIntegrationExternalImageOriginalNotDownloaded(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001170.000000",
			User: "U01",
			Text: "Images from an external service",
			Files: []slack.File{
				{
					ID:                 "F-EXTIMG",
					Name:               "diagram.png",
					Mimetype:           "image/png",
					Size:               500, // under the limit: only is_external keeps the original out
					Mode:               "external",
					IsExternal:         true,
					URLPrivate:         "{{base}}/external/diagram.png",
					URLPrivateDownload: "{{base}}/external/download/diagram.png",
					Thumb480:           "{{base}}/files/diagram-thumb.png",
				},
				{
					ID:         "F-EXTBIG",
					Name:       "poster.png",
					Mimetype:   "image/png",
					Size:       2 << 20, // over the 1MB limit, yet there is no original to skip
					Mode:       "external",
					IsExternal: true,
					URLPrivate: "{{base}}/external/poster.png",
					Thumb360:   "{{base}}/files/poster-thumb.png",
				},
				{
					ID:         "F-EXTFAIL",
					Name:       "chart.png",
					Mimetype:   "image/png",
					Mode:       "external",
					IsExternal: true,
					URLPrivate: "{{base}}/external/chart.png",
					Thumb360:   "{{base}}/files/chart-thumb.png", // not served: 404
				},
				{
					ID:         "F-EXTNOTHUMB",
					Name:       "photo.jpg",
					Mimetype:   "image/jpeg",
					Mode:       "external",
					IsExternal: true,
					URLPrivate: "{{base}}/external/photo.jpg",
				},
			},
		},
	}
	// The external service answers with a sign-in page, as one might without
	// its own credentials. None of these URLs may be requested.
	externalPaths := []string{
		"/external/diagram.png",
		"/external/download/diagram.png",
		"/external/poster.png",
		"/external/chart.png",
		"/external/photo.jpg",
	}
	for _, path := range externalPaths {
		sc.Assets[path] = fakeAsset{ContentType: "text/html", Body: "<html>sign in</html>"}
	}
	sc.Assets["/files/diagram-thumb.png"] = pngAsset("diagram-thumb")
	sc.Assets["/files/poster-thumb.png"] = pngAsset("poster-thumb")

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	for _, path := range externalPaths {
		if n := got.Server.Count(path); n != 0 {
			t.Fatalf("%s requested %d times, want 0", path, n)
		}
	}

	// Each file records only its thumbnail, if it has one: no upload_original
	// entry, saved or skipped by size.
	entries := readManifestEntries(t, got.OutputDir)
	var records []string
	for _, e := range entries {
		if e.FileID != "" {
			records = append(records, e.FileID+" "+e.Kind+" "+e.Status)
		}
	}
	wantRecords := []string{
		"F-EXTIMG upload_thumb saved",
		"F-EXTBIG upload_thumb saved",
		"F-EXTFAIL upload_thumb failed",
	}
	if strings.Join(records, "\n") != strings.Join(wantRecords, "\n") {
		t.Fatalf("manifest file entries = %q, want %q", records, wantRecords)
	}

	// The saved thumbnails show without a link to an original, over the note.
	const externalNote = `<div class="asset-note">(外部サービス連携の画像のため original は保存対象外)</div>`
	for _, f := range []struct{ id, name string }{{"F-EXTIMG", "diagram.png"}, {"F-EXTBIG", "poster.png"}} {
		thumb, _ := findManifest(entries, func(e manifestEntryFull) bool { return e.FileID == f.id })
		mustContain(t, body, `<img class="upload-thumb" src="`+thumb.LocalPath+`" alt="`+f.name+`">`+externalNote)
	}
	for _, row := range []string{
		`<span class="file-link unavailable">📄 chart.png</span><div class="asset-note">画像の取得に失敗しました。</div>`,
		`<span class="file-link unavailable">📄 photo.jpg</span><div class="asset-note">(外部サービス連携の画像のため保存対象外)</div>`,
	} {
		mustContain(t, body, row)
	}
	mustNotContain(t, body, "assets/uploads/originals/")
	mustNotContain(t, body, "サイズ上限超過")
	mustNotContain(t, body, "サイズオーバー")

	assertWarnings(t, got.Logs, "WARN: asset failed (upload_thumb): unexpected HTTP 404")
	const counts = "2 saved, 0 skipped by size limit, 1 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
}

// --- case 11d: an image with no original URL reads the same at any size ------

// An image Slack gave a thumbnail but no download URL (neither
// url_private_download nor url_private) has no original to fetch, so the size
// limit has no original to keep out either (Issue #247). Over the limit or
// under it, the thumbnail is saved and shown like any other, but opens nothing
// and notes that the original cannot be fetched; no upload_original entry is
// recorded and nothing counts as skipped by size limit. A thumbnail that fails
// reads as the failure it is, not as a file the size limit kept out. An
// external image without a URL keeps the external note: is_external is told
// apart first, as for an attachment.
func TestRunIntegrationImageOriginalWithoutURL(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001180.000000",
			User: "U01",
			Text: "Images without an original URL",
			Files: []slack.File{
				{
					ID:       "F-NOORIG",
					Name:     "diagram.png",
					Mimetype: "image/png",
					Size:     500, // under the 1MB limit
					Thumb480: "{{base}}/files/diagram-thumb.png",
				},
				{
					ID:       "F-NOORIGBIG",
					Name:     "poster.png",
					Mimetype: "image/png",
					Size:     2 << 20, // over the 1MB limit, yet there is no original to skip
					Thumb360: "{{base}}/files/poster-thumb.png",
				},
				{
					ID:       "F-NOORIGFAIL",
					Name:     "chart.png",
					Mimetype: "image/png",
					Size:     2 << 20,
					Thumb360: "{{base}}/files/chart-thumb.png", // not served: 404
				},
				{
					ID:         "F-EXTNOURL",
					Name:       "photo.png",
					Mimetype:   "image/png",
					Mode:       "external",
					IsExternal: true,
					Thumb360:   "{{base}}/files/photo-thumb.png",
				},
			},
		},
	}
	sc.Assets["/files/diagram-thumb.png"] = pngAsset("diagram-thumb")
	sc.Assets["/files/poster-thumb.png"] = pngAsset("poster-thumb")
	sc.Assets["/files/photo-thumb.png"] = pngAsset("photo-thumb")

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// Each file records only its thumbnail: no upload_original entry, saved or
	// skipped by size.
	entries := readManifestEntries(t, got.OutputDir)
	var records []string
	for _, e := range entries {
		if e.SourceURL == "" {
			t.Fatalf("manifest entry %+v has no source_url", e)
		}
		if e.FileID != "" {
			records = append(records, e.FileID+" "+e.Kind+" "+e.Status)
		}
	}
	wantRecords := []string{
		"F-NOORIG upload_thumb saved",
		"F-NOORIGBIG upload_thumb saved",
		"F-NOORIGFAIL upload_thumb failed",
		"F-EXTNOURL upload_thumb saved",
	}
	if strings.Join(records, "\n") != strings.Join(wantRecords, "\n") {
		t.Fatalf("manifest file entries = %q, want %q", records, wantRecords)
	}

	// The saved thumbnails show without a link to an original, over the note:
	// the same one under the limit and over it.
	const (
		note         = `<div class="asset-note">(original は取得できないため保存対象外)</div>`
		externalNote = `<div class="asset-note">(外部サービス連携の画像のため original は保存対象外)</div>`
	)
	for _, f := range []struct{ id, name, note string }{
		{"F-NOORIG", "diagram.png", note},
		{"F-NOORIGBIG", "poster.png", note},
		{"F-EXTNOURL", "photo.png", externalNote},
	} {
		thumb, _ := findManifest(entries, func(e manifestEntryFull) bool { return e.FileID == f.id })
		mustContain(t, body, `<img class="upload-thumb" src="`+thumb.LocalPath+`" alt="`+f.name+`">`+f.note)
	}
	mustContain(t, body, `<span class="file-link unavailable">📄 chart.png</span><div class="asset-note">画像の取得に失敗しました。</div>`)
	mustNotContain(t, body, "assets/uploads/originals/")
	mustNotContain(t, body, "サイズ上限超過")
	mustNotContain(t, body, "サイズオーバー")

	assertWarnings(t, got.Logs, "WARN: asset failed (upload_thumb): unexpected HTTP 404")
	const counts = "3 saved, 0 skipped by size limit, 1 failed"
	assertAssetsPhaseLine(t, got.Logs, "WARN: assets: "+counts)
	assertDoneSummary(t, got.Logs, "  assets: "+counts)
}

// --- case 12: thread replies over 1000 are truncated with a notice ----------

func TestRunIntegrationRepliesTruncated(t *testing.T) {
	t.Parallel()

	const parentTS = "1700001200.000000"
	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type:       "message",
			TS:         parentTS,
			ThreadTS:   parentTS,
			User:       "U01",
			Text:       "Big thread",
			ReplyCount: 1001,
		},
	}
	replies := make([]slack.Message, 0, 1001)
	for i := 1; i <= 1001; i++ {
		replies = append(replies, slack.Message{
			Type:     "message",
			TS:       fmt.Sprintf("1700001200.%06d", i),
			ThreadTS: parentTS,
			User:     "U01",
			Text:     fmt.Sprintf("reply %d", i),
		})
	}
	sc.Replies = map[string][]slack.Message{parentTS: replies}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// All replies up to the 1000 cap are kept, including the boundary value
	// reply 1000; only the 1001st is dropped. (reply 1000 present guards
	// against an off-by-one that cuts at 999.)
	mustContain(t, body, `<div class="message-body">reply 1</div>`)
	mustContain(t, body, `<div class="message-body">reply 1000</div>`)
	mustNotContain(t, body, "reply 1001")

	threadIdx := strings.Index(body, `<div class="thread">`)
	noticeIdx := strings.Index(body, `<div class="notice">取り扱える件数の上限に達しました。</div>`)
	if threadIdx < 0 || noticeIdx < 0 || noticeIdx < threadIdx {
		t.Fatalf("truncation notice should render inside the thread: thread=%d notice=%d", threadIdx, noticeIdx)
	}
	mustContain(t, body, `<span class="thread-label-count">1000+ messages</span>`)
}

// --- case 13: standard emoji -> Unicode, unknown shortcode stays literal -----

func TestRunIntegrationEmojiRendering(t *testing.T) {
	t.Parallel()

	res, err := emoji.NewResolver(nil)
	if err != nil {
		t.Fatalf("build emoji resolver: %v", err)
	}
	smile := res.Resolve("smile").Unicode
	if smile == "" {
		t.Fatalf("test setup: :smile: has no Unicode mapping")
	}

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{
			Type: "message",
			TS:   "1700001300.000000",
			User: "U01",
			Text: "Status :smile: and :definitely_not_a_real_emoji: done",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	// Standard emoji rendered as Unicode text directly (no image element).
	mustContain(t, body, smile)
	mustNotContain(t, body, `<img class="emoji"`)
	// Unknown shortcode (not standard, not custom) kept literally.
	mustContain(t, body, ":definitely_not_a_real_emoji:")
}

// --- bot author resolution (Issue #182, decision log 0054) -------------------

// savedAvatarPath is the assets/avatars/ path a PNG asset body is saved under.
// Saved file names are content hashes (decision log 0016 / 0052), so the test
// can derive the expected src without reading the manifest.
func savedAvatarPath(body string) string {
	return fmt.Sprintf("assets/avatars/%x.png", sha256.Sum256([]byte(body)))
}

// TestRunIntegrationBotAuthorResolution covers the name / avatar fallback chain
// for bot messages: a bot_message carrying only bot_id resolves through
// bots.info, an inline bot_profile with both name and icons needs no call at
// all, and a partial bot_profile or a bare username still takes its icon from
// bots.info. Repeated posts from the same app cost one call.
func TestRunIntegrationBotAuthorResolution(t *testing.T) {
	t.Parallel()

	const (
		idOnlyIcon   = "bots.info icon for the bot_id-only app"
		inlineIcon   = "inline bot_profile icon"
		namedBotIcon = "bots.info icon completing a partial bot_profile"
		usernameIcon = "bots.info icon for a username-only post"
	)

	sc := baseScenario()
	sc.Assets = map[string]fakeAsset{
		"/files/bot-id-only.png":  pngAsset(idOnlyIcon),
		"/files/bot-inline.png":   pngAsset(inlineIcon),
		"/files/bot-named.png":    pngAsset(namedBotIcon),
		"/files/bot-username.png": pngAsset(usernameIcon),
	}
	sc.Bots = map[string]slack.Bot{
		"B001": {ID: "B001", Name: "Deploy Bot", AppID: "A001", Icons: botIcons("{{base}}/files/bot-id-only.png")},
		"B003": {ID: "B003", Name: "bots.info name", AppID: "A003", Icons: botIcons("{{base}}/files/bot-named.png")},
		"B004": {ID: "B004", Name: "bots.info name", AppID: "A004", Icons: botIcons("{{base}}/files/bot-username.png")},
	}
	sc.Messages = []slack.Message{
		// 1. bot_id only: the exact shape of a slash command / webhook post.
		{Type: "message", Subtype: "bot_message", TS: "1700000701.000000", BotID: "B001", Text: "Deployment finished"},
		// 6. same bot_id again: still one bots.info call.
		{Type: "message", Subtype: "bot_message", TS: "1700000702.000000", BotID: "B001", Text: "Deployment finished again"},
		// 2. complete bot_profile: no bots.info call needed.
		{
			Type: "message", Subtype: "bot_message", TS: "1700000703.000000", BotID: "B002",
			BotProfile: botProfileFull("Inline Bot", "{{base}}/files/bot-inline.png"),
			Text:       "Inline profile post",
		},
		// 3. bot_profile.name without icons: name stays, icon comes from bots.info.
		{
			Type: "message", Subtype: "bot_message", TS: "1700000704.000000", BotID: "B003",
			BotProfile: botProfileName("Named Bot"), Text: "Partial profile post",
		},
		// 4. username only: username stays, icon comes from bots.info.
		{
			Type: "message", Subtype: "bot_message", TS: "1700000705.000000", BotID: "B004",
			Username: "Webhook", Text: "Webhook event received",
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="author">Deploy Bot</span>`)
	mustContain(t, body, `<img src="`+savedAvatarPath(idOnlyIcon)+`" alt="">`)
	mustNotContain(t, body, `<span class="author">B001</span>`)

	mustContain(t, body, `<span class="author">Inline Bot</span>`)
	mustContain(t, body, `<img src="`+savedAvatarPath(inlineIcon)+`" alt="">`)

	mustContain(t, body, `<span class="author">Named Bot</span>`)
	mustContain(t, body, `<img src="`+savedAvatarPath(namedBotIcon)+`" alt="">`)

	mustContain(t, body, `<span class="author">Webhook</span>`)
	mustContain(t, body, `<img src="`+savedAvatarPath(usernameIcon)+`" alt="">`)

	// bots.info name never overrides an inline override.
	mustNotContain(t, body, `<span class="author">bots.info name</span>`)
	// No bot fell back to the initial placeholder.
	mustNotContain(t, body, `<span class="avatar-fallback">B</span>`)

	// One call per unique bot ID that needed resolving; B002 needed none.
	assertEndpointCounts(t, got.Server, map[string]int{"/api/bots.info": 3})

	var api struct {
		Bots map[string]struct {
			Name      string `json:"name"`
			AvatarURL string `json:"avatar_url"`
		} `json:"bots"`
	}
	readJSON(t, filepath.Join(got.OutputDir, ".cache/slack_api_cache.json"), &api)
	if len(api.Bots) != 3 {
		t.Fatalf("cached bots = %d (%v), want 3", len(api.Bots), api.Bots)
	}
	if cached := api.Bots["B001"]; cached.Name != "Deploy Bot" || !strings.HasSuffix(cached.AvatarURL, "/files/bot-id-only.png") {
		t.Fatalf("cached bot B001 = %+v, want the bots.info name and icon URL", cached)
	}
}

// TestRunIntegrationBotInfoFailureFallsBack pins the failure path: an
// unresolvable bot ID warns and keeps the previous bot_id / initial rendering,
// and the export still succeeds (same treatment as a failed users.info).
func TestRunIntegrationBotInfoFailureFallsBack(t *testing.T) {
	t.Parallel()

	sc := baseScenario()
	sc.Messages = []slack.Message{
		{Type: "message", Subtype: "bot_message", TS: "1700000801.000000", BotID: "B404", Text: "Orphaned bot post"},
	}

	got, _, err := runExportScenarioRaw(t, sc, renderingOptions(t))
	if err != nil {
		t.Fatalf("Run() error = %v, want success despite the bots.info failure", err)
	}
	body := readIndexHTML(t, got.OutputDir)

	mustContain(t, body, `<span class="author">B404</span>`)
	mustContain(t, body, `<span class="avatar-fallback">B</span>`)

	logs := strings.Join(got.Logs, "\n")
	if !strings.Contains(logs, "could not resolve bot B404") || !strings.Contains(logs, "bot_not_found") {
		t.Fatalf("logs missing the bots.info warning:\n%s", logs)
	}
}

// TestRunIntegrationBotAppChip pins the APP chip: it marks every app post —
// bot_id only, inline bot_profile, and a bot user posting through
// chat.postMessage (users.info is_bot) — on the timeline and inside threads,
// and never marks a person, a system row or a thread participant avatar.
func TestRunIntegrationBotAppChip(t *testing.T) {
	t.Parallel()

	const parentTS = "1700000901.000000"
	sc := baseScenario()
	botUser := testUser("U03", "buildbot", "Build Bot", "Build Bot", "")
	botUser.IsBot = true
	sc.Users["U03"] = botUser
	sc.Bots = map[string]slack.Bot{
		"B001": {ID: "B001", Name: "Deploy Bot", AppID: "A001"},
	}
	sc.Messages = []slack.Message{
		{Type: "message", TS: parentTS, ThreadTS: parentTS, User: "U01", Text: "Human parent", ReplyCount: 1},
		{Type: "message", Subtype: "bot_message", TS: "1700000902.000000", BotID: "B001", Text: "bot_id only post"},
		{
			Type: "message", Subtype: "bot_message", TS: "1700000903.000000", BotID: "B002",
			BotProfile: botProfileName("Inline Bot"), Text: "bot_profile post",
		},
		// A bot user posting through chat.postMessage: a plain user ID, only
		// users.info is_bot marks it as an app.
		{Type: "message", TS: "1700000904.000000", User: "U03", Text: "bot user post"},
		{Type: "message", Subtype: "channel_join", TS: "1700000905.000000", User: "U02", Text: "<@U02> has joined the channel"},
	}
	sc.Replies = map[string][]slack.Message{
		parentTS: {
			{Type: "message", Subtype: "bot_message", TS: "1700000906.000000", ThreadTS: parentTS, BotID: "B001", Text: "bot reply"},
		},
	}

	got := runExportScenario(t, sc, renderingOptions(t))
	body := readIndexHTML(t, got.OutputDir)

	for _, author := range []string{"Deploy Bot", "Inline Bot", "Build Bot"} {
		mustContain(t, body, `<span class="author">`+author+`</span><span class="badge-app">APP</span>`)
	}
	// Exactly the three timeline app posts and the one thread reply: the human
	// post, the system row and the thread participant avatar are all excluded.
	mustContain(t, body, `<span class="system-body">`)
	mustContain(t, body, `<span class="thread-participant">`)
	if got := strings.Count(body, `<span class="badge-app">APP</span>`); got != 4 {
		t.Fatalf("badge-app count = %d, want 4 (3 timeline posts + 1 thread reply)", got)
	}
	mustNotContain(t, body, `<span class="author">Alice</span><span class="badge-app">`)
}
