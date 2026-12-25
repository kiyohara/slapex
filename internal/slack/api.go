package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"time"
)

// AuthTest is the auth.test result used to resolve the workspace.
type AuthTest struct {
	URL    string `json:"url"`
	Team   string `json:"team"`
	TeamID string `json:"team_id"`
	User   string `json:"user"`
	UserID string `json:"user_id"`
	BotID  string `json:"bot_id"`
}

func (c *Client) AuthTest(ctx context.Context) (*AuthTest, error) {
	var out AuthTest
	if _, err := c.call(ctx, "auth.test", url.Values{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// TeamInfo is the team.info result used for workspace display details.
type TeamInfo struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Domain string   `json:"domain"`
	Icon   TeamIcon `json:"icon"`
}

// TeamIcon is the subset of team.info icon URLs slapex may render.
type TeamIcon struct {
	Image34      string `json:"image_34"`
	Image44      string `json:"image_44"`
	Image68      string `json:"image_68"`
	Image88      string `json:"image_88"`
	Image102     string `json:"image_102"`
	Image132     string `json:"image_132"`
	Image230     string `json:"image_230"`
	ImageDefault bool   `json:"image_default"`
}

func (c *Client) TeamInfo(ctx context.Context) (*TeamInfo, error) {
	var out struct {
		Team TeamInfo `json:"team"`
	}
	if _, err := c.call(ctx, "team.info", url.Values{}, &out); err != nil {
		return nil, err
	}
	return &out.Team, nil
}

// Channel is the subset of the conversations.list item slapex uses.
type Channel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	IsPrivate  bool   `json:"is_private"`
	IsArchived bool   `json:"is_archived"`
	IsMember   bool   `json:"is_member"`
}

func (c *Client) ListChannels(ctx context.Context) ([]Channel, error) {
	var channels []Channel
	cursor := ""
	for {
		params := url.Values{
			"types":            {"public_channel,private_channel"},
			"exclude_archived": {"false"},
			"limit":            {strconv.Itoa(pageLimit)},
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		var page struct {
			Channels []Channel `json:"channels"`
		}
		next, err := c.call(ctx, "conversations.list", params, &page)
		if err != nil {
			return nil, err
		}
		channels = append(channels, page.Channels...)
		if next == "" {
			return channels, nil
		}
		cursor = next
	}
}

// Message is the subset of a Slack message slapex renders.
type Message struct {
	Type       string      `json:"type"`
	Subtype    string      `json:"subtype"`
	TS         string      `json:"ts"`
	ThreadTS   string      `json:"thread_ts"`
	User       string      `json:"user"`
	Inviter    string      `json:"inviter"`
	BotID      string      `json:"bot_id"`
	AppID      string      `json:"app_id"`
	Username   string      `json:"username"`
	BotProfile *BotProfile `json:"bot_profile"`
	Text       string      `json:"text"`
	ReplyCount int         `json:"reply_count"`
	Edited     *struct {
		TS string `json:"ts"`
	} `json:"edited"`
	Files       []File       `json:"files"`
	Attachments []Attachment `json:"attachments"`
	Reactions   []Reaction   `json:"reactions"`
	// MCPApp and Blocks carry the attribution of a post an app made on the
	// user's behalf through Slack's MCP server (slack-api-usage.md
	// 「MCP server 経由の投稿」, decision log 0072).
	MCPApp *MCPApp `json:"mcp_app"`
	Blocks []Block `json:"blocks"`
}

// MCPApp is the app a user posted through with Slack's MCP server. Slack
// attaches it only to newer such posts and does not document it; slapex
// observed it on 2026-12-16 (decision log 0072).
type MCPApp struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Icons BotIcons `json:"icons"`
}

// Block is the part of a Block Kit block slapex reads. Elements stays raw
// because its shape differs between block types (a button's text is an
// object, not a string) and slapex reads it from one block only.
type Block struct {
	Type     string          `json:"type"`
	BlockID  string          `json:"block_id"`
	Elements json.RawMessage `json:"elements"`
}

// mcpAttributionBlockID names the context block Slack's MCP server appends to
// a post an app made on the user's behalf. Its mrkdwn element repeats the
// footer at the end of text, such as "*使用して送信されました* Cursor".
const mcpAttributionBlockID = "mcp_attribution_footer"

// MCPAttribution returns the mrkdwn of the message's MCP attribution block, or
// "" when the message has none or its first element is not a mrkdwn text.
func (m *Message) MCPAttribution() string {
	for _, b := range m.Blocks {
		if b.Type != "context" || b.BlockID != mcpAttributionBlockID {
			continue
		}
		var elements []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if json.Unmarshal(b.Elements, &elements) != nil || len(elements) == 0 || elements[0].Type != "mrkdwn" {
			return ""
		}
		return elements[0].Text
	}
	return ""
}

// BotProfile is the inline app profile Slack attaches to some bot messages.
// It is absent on messages posted through a slash command response,
// an incoming webhook or response_url, which carry only bot_id
// (doc/design/slack-api-usage.md, decision log 0054).
type BotProfile struct {
	ID    string   `json:"id"`
	AppID string   `json:"app_id"`
	Name  string   `json:"name"`
	Icons BotIcons `json:"icons"`
}

// BotIcons is the subset of app icon URLs slapex may render, shared by
// bot_profile.icons and the bots.info bot object.
type BotIcons struct {
	Image36 string `json:"image_36"`
	Image48 string `json:"image_48"`
	Image72 string `json:"image_72"`
}

// URL returns the app icon slapex saves: the 72px image, falling back to the
// 48px image (the 36px image is too small for the avatar slot).
func (i BotIcons) URL() string {
	if i.Image72 != "" {
		return i.Image72
	}
	return i.Image48
}

// IsThreadParent reports whether the message starts a thread on the timeline.
func (m *Message) IsThreadParent() bool {
	return m.ThreadTS != "" && m.ThreadTS == m.TS && m.ReplyCount > 0
}

// File is the subset of the Slack file object slapex uses.
type File struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Mimetype           string `json:"mimetype"`
	Size               int64  `json:"size"`
	Mode               string `json:"mode"` // "tombstone" for deleted files, "hidden_by_limit" for files hidden by a Free plan limit
	IsExternal         bool   `json:"is_external"`
	URLPrivate         string `json:"url_private"`
	URLPrivateDownload string `json:"url_private_download"`
	Permalink          string `json:"permalink"`
	Thumb360           string `json:"thumb_360"`
	Thumb480           string `json:"thumb_480"`
	Thumb160           string `json:"thumb_160"`
	Thumb64            string `json:"thumb_64"`
}

// DownloadURL returns the preferred URL for fetching the original content.
func (f *File) DownloadURL() string {
	if f.URLPrivateDownload != "" {
		return f.URLPrivateDownload
	}
	return f.URLPrivate
}

// ThumbURL returns the preferred thumbnail for inline display.
func (f *File) ThumbURL() string {
	for _, u := range []string{f.Thumb480, f.Thumb360, f.Thumb160, f.Thumb64} {
		if u != "" {
			return u
		}
	}
	return ""
}

// Attachment is the subset of legacy attachments (URL unfurls) slapex uses.
type Attachment struct {
	ServiceName string `json:"service_name"`
	ServiceIcon string `json:"service_icon"`
	Title       string `json:"title"`
	TitleLink   string `json:"title_link"`
	Text        string `json:"text"`
	ImageURL    string `json:"image_url"`
	ThumbURL    string `json:"thumb_url"`
}

// PreviewImageURL returns the unfurl preview image, if any.
func (a *Attachment) PreviewImageURL() string {
	if a.ImageURL != "" {
		return a.ImageURL
	}
	return a.ThumbURL
}

type Reaction struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// MessagePredicate reports whether a fetched message should be retained.
type MessagePredicate func(*Message) bool

// History fetches timeline messages in [oldest, latest), up to maxMessages
// retained messages. It reports whether the fetch stopped because maxMessages
// was reached. As each page is done, kept, when not nil, gets the messages the
// page retained — up to maxMessages in all, so the page that reaches it may
// hand over fewer than the predicate kept, or none — and progress, when not
// nil, gets the number retained so far, unless the page reached maxMessages
// with more messages to retain. kept must not change the messages: they are
// the result's.
func (c *Client) History(ctx context.Context, channelID, oldest, latest string, maxMessages int, include MessagePredicate, kept func(page []Message), progress func(fetched int)) ([]Message, bool, error) {
	var messages []Message
	cursor := ""
	for {
		params := url.Values{
			"channel":   {channelID},
			"oldest":    {oldest},
			"inclusive": {"true"},
			"limit":     {strconv.Itoa(pageLimit)},
		}
		if latest != "" {
			params.Set("latest", latest)
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		var page struct {
			Messages []Message `json:"messages"`
		}
		next, err := c.call(ctx, "conversations.history", params, &page)
		if err != nil {
			return nil, false, err
		}
		pageStart := len(messages)
		for _, m := range page.Messages {
			if !timestampInRange(m.TS, oldest, latest) {
				continue
			}
			// Apply the predicate before the limit guard. This keeps truncated
			// false when every message beyond the retained limit is excluded,
			// while allowing callers to count examined exclusions explicitly.
			if include != nil && !include(&m) {
				continue
			}
			if len(messages) >= maxMessages {
				if kept != nil {
					kept(slices.Clip(messages[pageStart:]))
				}
				return messages, true, nil
			}
			messages = append(messages, m)
		}
		if kept != nil {
			kept(slices.Clip(messages[pageStart:]))
		}
		if progress != nil {
			progress(len(messages))
		}
		if next == "" {
			return messages, false, nil
		}
		cursor = next
	}
}

func timestampInRange(ts, oldest, latest string) bool {
	// An unbounded caller continues to rely on conversations.history for the
	// lower-bound filtering. A bounded range is checked again locally so an
	// inclusive API response cannot leak its exact end boundary into the export.
	if latest == "" {
		return true
	}
	value, err := strconv.ParseFloat(ts, 64)
	if err != nil {
		return false
	}
	if oldest != "" {
		start, err := strconv.ParseFloat(oldest, 64)
		if err == nil && value < start {
			return false
		}
	}
	if latest != "" {
		end, err := strconv.ParseFloat(latest, 64)
		if err == nil && value >= end {
			return false
		}
	}
	return true
}

// Thread fetches a thread parent and its replies, up to maxReplies replies.
// It reports whether the replies were truncated at the limit.
func (c *Client) Thread(ctx context.Context, channelID, threadTS string, maxReplies int) (*Message, []Message, bool, error) {
	var parent *Message
	var replies []Message
	cursor := ""
	for {
		params := url.Values{
			"channel": {channelID},
			"ts":      {threadTS},
			"limit":   {strconv.Itoa(pageLimit)},
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		var page struct {
			Messages []Message `json:"messages"`
		}
		next, err := c.call(ctx, "conversations.replies", params, &page)
		if err != nil {
			return nil, nil, false, err
		}
		for _, m := range page.Messages {
			if m.TS == threadTS {
				copy := m
				parent = &copy
				continue
			}
			if len(replies) >= maxReplies {
				return parent, replies, true, nil
			}
			replies = append(replies, m)
		}
		if next == "" {
			return parent, replies, false, nil
		}
		cursor = next
	}
}

// Replies fetches thread replies without returning the parent message.
func (c *Client) Replies(ctx context.Context, channelID, threadTS string, maxReplies int) ([]Message, bool, error) {
	_, replies, truncated, err := c.Thread(ctx, channelID, threadTS, maxReplies)
	return replies, truncated, err
}

// User is the subset of users.info slapex uses for display names and avatars.
type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	RealName string `json:"real_name"`
	Deleted  bool   `json:"deleted"`
	IsBot    bool   `json:"is_bot"`
	Profile  struct {
		DisplayName string `json:"display_name"`
		RealName    string `json:"real_name"`
		Image48     string `json:"image_48"`
		Image72     string `json:"image_72"`
	} `json:"profile"`
}

// DisplayName resolves the name to show, falling back to the user ID.
func (u *User) DisplayName() string {
	for _, name := range []string{u.Profile.DisplayName, u.Profile.RealName, u.RealName, u.Name} {
		if name != "" {
			return name
		}
	}
	return u.ID
}

func (c *Client) UserInfo(ctx context.Context, userID string) (*User, error) {
	var out struct {
		User User `json:"user"`
	}
	if _, err := c.call(ctx, "users.info", url.Values{"user": {userID}}, &out); err != nil {
		return nil, err
	}
	return &out.User, nil
}

// Bot is the subset of bots.info slapex uses to resolve the display name and
// icon of a bot message that carries only bot_id (decision log 0054).
type Bot struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	AppID   string   `json:"app_id"`
	UserID  string   `json:"user_id"`
	Deleted bool     `json:"deleted"`
	Icons   BotIcons `json:"icons"`
}

// BotInfo resolves one bot ID (a "B..." ID from a bot_message) through
// bots.info. The user token scope users:read already covers it, so no manifest
// change is needed (doc/help/slack-app-setup.md).
func (c *Client) BotInfo(ctx context.Context, botID string) (*Bot, error) {
	var out struct {
		Bot Bot `json:"bot"`
	}
	if _, err := c.call(ctx, "bots.info", url.Values{"bot": {botID}}, &out); err != nil {
		return nil, err
	}
	return &out.Bot, nil
}

// EmojiList returns the workspace custom emoji map (name -> URL or alias:name).
func (c *Client) EmojiList(ctx context.Context) (map[string]string, error) {
	var out struct {
		Emoji map[string]string `json:"emoji"`
	}
	if _, err := c.call(ctx, "emoji.list", url.Values{}, &out); err != nil {
		return nil, err
	}
	return out.Emoji, nil
}

// FormatTS renders whole Unix seconds as a Slack ts parameter value.
func FormatTS(sec int64) string {
	return fmt.Sprintf("%d.000000", sec)
}

// FormatTimeTS renders t as a Slack ts parameter value to the microsecond, the
// six decimal places of a Slack ts. A finer part is rounded down, so a caller
// that needs another rounding applies it to t first.
func FormatTimeTS(t time.Time) string {
	micros := t.UnixMicro()
	sign := ""
	if micros < 0 {
		sign = "-"
		micros = -micros
	}
	return fmt.Sprintf("%s%d.%06d", sign, micros/1e6, micros%1e6)
}
