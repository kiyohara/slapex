package slack

import (
	"encoding/json"
	"testing"
)

// TestMessageMCPAttribution decodes messages shaped like the raw
// conversations.history responses seen on 2026-12-16 (decision log 0072),
// with fictional values.
func TestMessageMCPAttribution(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		json    string
		want    string
		wantApp *MCPApp
	}{
		{
			name: "newer post with mcp_app",
			json: `{"type":"message","user":"U01","text":"hi *Sent using* Cursor",
				"mcp_app":{"id":"A01","name":"Cursor","icons":{"image_32":"https://avatars.example.test/a_32.png","image_48":"https://avatars.example.test/a_48.png","image_72":"https://avatars.example.test/a_72.png"}},
				"blocks":[{"type":"rich_text","block_id":"b1","elements":[{"type":"rich_text_section","elements":[{"type":"text","text":"hi"}]}]},
					{"type":"context","block_id":"mcp_attribution_footer","elements":[{"type":"mrkdwn","text":"*Sent using* Cursor","verbatim":false}]}]}`,
			want: "*Sent using* Cursor",
			wantApp: &MCPApp{ID: "A01", Name: "Cursor", Icons: BotIcons{
				Image48: "https://avatars.example.test/a_48.png",
				Image72: "https://avatars.example.test/a_72.png",
			}},
		},
		{
			name: "older post without mcp_app",
			json: `{"type":"message","user":"U01","text":"hi *Sent using* Cursor",
				"blocks":[{"type":"context","block_id":"mcp_attribution_footer","elements":[{"type":"mrkdwn","text":"*Sent using* Cursor"}]}]}`,
			want: "*Sent using* Cursor",
		},
		{
			// A button's text is an object: the other blocks must still decode.
			name: "other blocks with object texts",
			json: `{"type":"message","text":"pick",
				"blocks":[{"type":"section","block_id":"s1","text":{"type":"mrkdwn","text":"pick"}},
					{"type":"actions","block_id":"a1","elements":[{"type":"button","text":{"type":"plain_text","text":"OK"}}]}]}`,
		},
		{
			name: "context block with another id",
			json: `{"type":"message","text":"x",
				"blocks":[{"type":"context","block_id":"other","elements":[{"type":"mrkdwn","text":"*Sent using* Cursor"}]}]}`,
		},
		{
			name: "attribution block starting with an image",
			json: `{"type":"message","text":"x",
				"blocks":[{"type":"context","block_id":"mcp_attribution_footer","elements":[{"type":"image","image_url":"https://example.test/i.png","alt_text":"i"}]}]}`,
		},
		{
			name: "no blocks",
			json: `{"type":"message","text":"x"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var m Message
			if err := json.Unmarshal([]byte(tc.json), &m); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got := m.MCPAttribution(); got != tc.want {
				t.Errorf("MCPAttribution() = %q, want %q", got, tc.want)
			}
			switch {
			case tc.wantApp == nil && m.MCPApp != nil:
				t.Errorf("MCPApp = %+v, want nil", *m.MCPApp)
			case tc.wantApp != nil && (m.MCPApp == nil || *m.MCPApp != *tc.wantApp):
				t.Errorf("MCPApp = %+v, want %+v", m.MCPApp, *tc.wantApp)
			}
		})
	}
}
