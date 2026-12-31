// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package linqgo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/linq-team/linq-go/internal/apijson"
	"github.com/linq-team/linq-go/internal/apiquery"
	"github.com/linq-team/linq-go/internal/requestconfig"
	"github.com/linq-team/linq-go/option"
	"github.com/linq-team/linq-go/packages/pagination"
	"github.com/linq-team/linq-go/packages/param"
	"github.com/linq-team/linq-go/packages/respjson"
	"github.com/linq-team/linq-go/shared"
	"github.com/linq-team/linq-go/shared/constant"
)

// ChatService contains methods and other services that help with interacting with
// the linq-api-v3 API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewChatService] method instead.
type ChatService struct {
	Options []option.RequestOption
	// A Chat is a conversation thread with one or more participants.
	//
	// To begin a chat, you must create a Chat with at least one recipient handle.
	// Including multiple handles creates a group chat.
	//
	// When creating a chat, the `from` field specifies which of your authorized phone
	// numbers the message originates from. Your authentication token grants access to
	// one or more phone numbers, but the `from` field determines the actual sender.
	//
	// **Handle Format:**
	//
	//   - Handles can be phone numbers or email addresses
	//   - Phone numbers MUST be in E.164 format (starting with +)
	//   - Phone format: `+[country code][subscriber number]`
	//   - Example phone: `+12223334444` (US), `+442071234567` (UK), `+81312345678`
	//     (Japan)
	//   - Example email: `user@example.com`
	//   - No spaces, dashes, or parentheses in phone numbers
	Participants ChatParticipantService
	// A Chat is a conversation thread with one or more participants.
	//
	// To begin a chat, you must create a Chat with at least one recipient handle.
	// Including multiple handles creates a group chat.
	//
	// When creating a chat, the `from` field specifies which of your authorized phone
	// numbers the message originates from. Your authentication token grants access to
	// one or more phone numbers, but the `from` field determines the actual sender.
	//
	// **Handle Format:**
	//
	//   - Handles can be phone numbers or email addresses
	//   - Phone numbers MUST be in E.164 format (starting with +)
	//   - Phone format: `+[country code][subscriber number]`
	//   - Example phone: `+12223334444` (US), `+442071234567` (UK), `+81312345678`
	//     (Japan)
	//   - Example email: `user@example.com`
	//   - No spaces, dashes, or parentheses in phone numbers
	Typing ChatTypingService
	// Messages are individual communications within a chat thread.
	//
	// Messages can include text, media attachments, rich link previews, special
	// effects (like confetti or fireworks), and reactions. All messages are associated
	// with a specific chat and sent from a phone number you own.
	//
	// Messages support delivery status tracking, read receipts, and editing
	// capabilities.
	//
	// ## Rich Link Previews
	//
	// Send a URL as a `link` part to deliver it with a rich preview card showing the
	// page's title, description, and image (when available). A `link` part must be the
	// **only** part in the message — it cannot be combined with text or media parts.
	// To send a URL without a preview card, include it in a `text` part instead.
	//
	// **Limitations:**
	//
	// - A `link` part cannot be combined with other parts in the same message.
	// - Maximum URL length: 2,048 characters.
	//
	// ## App Clips
	//
	// An `app_clip` part sends a **registered App Clip** — not only Linq's Apple Pay
	// checkout, but any partner's own App Clip. Like a `link` part it must be the
	// **only** part in the message, and it is **iMessage only** — it never downgrades
	// to SMS or RCS. The payment-checkout use of this part is covered in the
	// **Payments** section.
	//
	// ## Ephemeral Messages (Privacy Tier)
	//
	// For regulated or sensitive conversations, opt in to the **ephemeral messages**
	// tier by contacting your Linq support contact. When enabled, every message on the
	// covered phone numbers is given a fixed **24-hour retention window**. After that
	// window, the message's text, formatting, and attachment references are no longer
	// retrievable through the API — see the Attachments row below for how the
	// attachment media itself is handled. Metadata about the message is retained:
	// message identifiers, timestamps, phone numbers, and delivery state. Metadata
	// retention is not bounded by this window. Bounded operational copies, such as
	// backups and delivery queues, expire on their own separate schedules. There is no
	// per-message flag; ephemerality is applied automatically based on your
	// configuration.
	//
	// The window is fixed at **24 hours** from when the message is created. It cannot
	// be shortened or changed through the API.
	//
	// You can request it at two scopes:
	//
	// | Scope                | Effect                                                                                                                                                         |
	// | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
	// | **Partner-wide**     | Every outbound and inbound message on every phone number under your account has its content removed from the API surface after 24 hours. Metadata is retained. |
	// | **Per phone number** | Only the specified phone numbers have message content removed from the API surface this way. The rest follow the standard message-retention policy.            |
	//
	// **Behavioral differences vs the standard default:**
	//
	// | Aspect                  | Standard                                           | Ephemeral                                                                                                                                                                                                                                                                                                                                  |
	// | ----------------------- | -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
	// | Retention               | Retained per the standard message-retention policy | **Hard backstop: 24 hours** from when the message is created                                                                                                                                                                                                                                                                               |
	// | After expiry            | Message stays retrievable                          | Message content is no longer retrievable — `GET /v3/messages/{messageId}` returns `404` and it no longer appears in `GET /v3/chats/{chatId}/messages`                                                                                                                                                                                      |
	// | Content on expiry       | N/A                                                | Text, subject, formatting, and attachment references are removed from the API surface, not blanked out in place. Metadata (identifiers, timestamps, phone numbers, delivery state) is retained; its retention is not bounded by this window                                                                                                |
	// | Attachments             | Retained                                           | Media sent on the **ephemeral attachments tier** is removed on its own storage backstop — within roughly 24–48 hours of upload — independently of the message window, so it can outlast the 24-hour message window. Attachments on the persistent tier (including pre-uploads via `POST /v3/attachments`) are kept until you `DELETE` them |
	// | Cross-partner isolation | Enforced                                           | Enforced                                                                                                                                                                                                                                                                                                                                   |
	//
	// **How the retention window works:**
	//
	//   - The window runs from **message creation** (`created_at`). It is fixed at 24
	//     hours and cannot be set per message.
	//   - Attachment media follows its own storage backstop rather than the message
	//     window — see the Attachments row above.
	//   - Expiry is delivery-independent — the clock starts when the message is created,
	//     not when it is delivered or read.
	//   - **Deletion happens shortly _after_ the window, not exactly at it.** A
	//     background sweep runs every ~5 minutes, so a message typically stops being
	//     retrievable within about 5 minutes of its expiry, and longer while a backlog
	//     is being worked through. Treat the window as the guaranteed _minimum_
	//     retention, never as an exact deletion time or an upper bound.
	//
	// **What you observe:**
	//
	//   - **No expiry timestamp is exposed.** API responses and webhook payloads do not
	//     include the deletion time. It is always `created_at` + 24 hours.
	//   - **No deletion webhook is sent.** There is no `message.deleted` event — a
	//     message simply stops being retrievable once its window passes.
	//   - **The attachment backstop is separate from the message window.** API
	//     retrievability (the `404` behavior above) ends at the 24-hour window.
	//     Ephemeral-tier media objects are removed on their own storage backstop —
	//     within roughly 24–48 hours of upload — which is independent of the message
	//     window and can outlast the 24-hour window. Removal of the corresponding
	//     entries from the sending device happens asynchronously and can complete after
	//     the backstop.
	//   - **Delivery is unaffected.** Ephemeral messages send, deliver, and fire the
	//     usual `message.sent` / `message.received` and status webhooks exactly like
	//     standard messages. Only retention changes.
	//
	// **When to choose ephemeral:**
	//
	//   - You have a compliance requirement that the platform must not retain message
	//     content beyond a short window.
	//   - The conversation is high-sensitivity (PHI, financial, identity verification)
	//     and you do not want it sitting in storage long-term.
	//   - Your application is the system of record — you capture what you need from the
	//     delivery webhook in real time and do not rely on reading message history back
	//     from Linq later.
	//
	// **Important:** ephemeral applies in _both directions_ — messages you send
	// **and** messages received by the phone numbers in that scope. Because Linq can
	// no longer return the message once its window passes, persist anything you need
	// to keep from the webhook payload at the time it is delivered.
	Messages ChatMessageService
	// Request a contact's location, retrieve location for contacts sharing with you,
	// and subscribe to webhooks when someone starts or stops sharing.
	//
	// **Coordinates** are returned in
	// [GeoJSON](https://datatracker.ietf.org/doc/html/rfc7946) format:
	// `[longitude, latitude]`.
	//
	// ### Reading location is poll-based
	//
	// Poll `GET /v3/chats/{chatId}/location` whenever you need the latest position.
	// **There is no webhook that pushes updated coordinates** — the
	// `location.sharing.started` / `location.sharing.stopped` webhooks fire only when
	// a contact begins or ends sharing, not on each position update. To track a moving
	// contact, poll the `GET` endpoint.
	//
	// ### Freshness
	//
	// Each feature's `properties.updated_at` tells you when that participant's phone
	// reported the location — use it to judge freshness. If a phone is off or has no
	// signal, you get its last known location with the time it had then.
	//
	// ### Polling guidance
	//
	// Locations refresh on Apple's cadence, not per request — polling faster than a
	// participant's location actually updates just returns the same position. Poll at
	// a modest interval (for example, once every few minutes per chat) rather than
	// continuously.
	//
	// ### Why is location empty after `location.sharing.started` fired?
	//
	// If the contact started sharing from the **standalone Find My app** instead of
	// the Messages conversation, the share may be tied to their **Apple ID email**
	// rather than their phone number — the webhook's `shared_by` field shows the email
	// in that case. Location is readable only through a chat with the handle that
	// shared, so `GET /v3/chats/{chatId}/location` on the phone-number chat stays
	// empty.
	//
	// The fix: have the contact stop sharing and re-share from **Find My inside the
	// Messages conversation** with your number.
	Location ChatLocationService
	// Messages are individual communications within a chat thread.
	//
	// Messages can include text, media attachments, rich link previews, special
	// effects (like confetti or fireworks), and reactions. All messages are associated
	// with a specific chat and sent from a phone number you own.
	//
	// Messages support delivery status tracking, read receipts, and editing
	// capabilities.
	//
	// ## Rich Link Previews
	//
	// Send a URL as a `link` part to deliver it with a rich preview card showing the
	// page's title, description, and image (when available). A `link` part must be the
	// **only** part in the message — it cannot be combined with text or media parts.
	// To send a URL without a preview card, include it in a `text` part instead.
	//
	// **Limitations:**
	//
	// - A `link` part cannot be combined with other parts in the same message.
	// - Maximum URL length: 2,048 characters.
	//
	// ## App Clips
	//
	// An `app_clip` part sends a **registered App Clip** — not only Linq's Apple Pay
	// checkout, but any partner's own App Clip. Like a `link` part it must be the
	// **only** part in the message, and it is **iMessage only** — it never downgrades
	// to SMS or RCS. The payment-checkout use of this part is covered in the
	// **Payments** section.
	//
	// ## Ephemeral Messages (Privacy Tier)
	//
	// For regulated or sensitive conversations, opt in to the **ephemeral messages**
	// tier by contacting your Linq support contact. When enabled, every message on the
	// covered phone numbers is given a fixed **24-hour retention window**. After that
	// window, the message's text, formatting, and attachment references are no longer
	// retrievable through the API — see the Attachments row below for how the
	// attachment media itself is handled. Metadata about the message is retained:
	// message identifiers, timestamps, phone numbers, and delivery state. Metadata
	// retention is not bounded by this window. Bounded operational copies, such as
	// backups and delivery queues, expire on their own separate schedules. There is no
	// per-message flag; ephemerality is applied automatically based on your
	// configuration.
	//
	// The window is fixed at **24 hours** from when the message is created. It cannot
	// be shortened or changed through the API.
	//
	// You can request it at two scopes:
	//
	// | Scope                | Effect                                                                                                                                                         |
	// | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
	// | **Partner-wide**     | Every outbound and inbound message on every phone number under your account has its content removed from the API surface after 24 hours. Metadata is retained. |
	// | **Per phone number** | Only the specified phone numbers have message content removed from the API surface this way. The rest follow the standard message-retention policy.            |
	//
	// **Behavioral differences vs the standard default:**
	//
	// | Aspect                  | Standard                                           | Ephemeral                                                                                                                                                                                                                                                                                                                                  |
	// | ----------------------- | -------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
	// | Retention               | Retained per the standard message-retention policy | **Hard backstop: 24 hours** from when the message is created                                                                                                                                                                                                                                                                               |
	// | After expiry            | Message stays retrievable                          | Message content is no longer retrievable — `GET /v3/messages/{messageId}` returns `404` and it no longer appears in `GET /v3/chats/{chatId}/messages`                                                                                                                                                                                      |
	// | Content on expiry       | N/A                                                | Text, subject, formatting, and attachment references are removed from the API surface, not blanked out in place. Metadata (identifiers, timestamps, phone numbers, delivery state) is retained; its retention is not bounded by this window                                                                                                |
	// | Attachments             | Retained                                           | Media sent on the **ephemeral attachments tier** is removed on its own storage backstop — within roughly 24–48 hours of upload — independently of the message window, so it can outlast the 24-hour message window. Attachments on the persistent tier (including pre-uploads via `POST /v3/attachments`) are kept until you `DELETE` them |
	// | Cross-partner isolation | Enforced                                           | Enforced                                                                                                                                                                                                                                                                                                                                   |
	//
	// **How the retention window works:**
	//
	//   - The window runs from **message creation** (`created_at`). It is fixed at 24
	//     hours and cannot be set per message.
	//   - Attachment media follows its own storage backstop rather than the message
	//     window — see the Attachments row above.
	//   - Expiry is delivery-independent — the clock starts when the message is created,
	//     not when it is delivered or read.
	//   - **Deletion happens shortly _after_ the window, not exactly at it.** A
	//     background sweep runs every ~5 minutes, so a message typically stops being
	//     retrievable within about 5 minutes of its expiry, and longer while a backlog
	//     is being worked through. Treat the window as the guaranteed _minimum_
	//     retention, never as an exact deletion time or an upper bound.
	//
	// **What you observe:**
	//
	//   - **No expiry timestamp is exposed.** API responses and webhook payloads do not
	//     include the deletion time. It is always `created_at` + 24 hours.
	//   - **No deletion webhook is sent.** There is no `message.deleted` event — a
	//     message simply stops being retrievable once its window passes.
	//   - **The attachment backstop is separate from the message window.** API
	//     retrievability (the `404` behavior above) ends at the 24-hour window.
	//     Ephemeral-tier media objects are removed on their own storage backstop —
	//     within roughly 24–48 hours of upload — which is independent of the message
	//     window and can outlast the 24-hour window. Removal of the corresponding
	//     entries from the sending device happens asynchronously and can complete after
	//     the backstop.
	//   - **Delivery is unaffected.** Ephemeral messages send, deliver, and fire the
	//     usual `message.sent` / `message.received` and status webhooks exactly like
	//     standard messages. Only retention changes.
	//
	// **When to choose ephemeral:**
	//
	//   - You have a compliance requirement that the platform must not retain message
	//     content beyond a short window.
	//   - The conversation is high-sensitivity (PHI, financial, identity verification)
	//     and you do not want it sitting in storage long-term.
	//   - Your application is the system of record — you capture what you need from the
	//     delivery webhook in real time and do not rely on reading message history back
	//     from Linq later.
	//
	// **Important:** ephemeral applies in _both directions_ — messages you send
	// **and** messages received by the phone numbers in that scope. Because Linq can
	// no longer return the message once its window passes, persist anything you need
	// to keep from the webhook payload at the time it is delivered.
	Polls ChatPollService
	// A Chat is a conversation thread with one or more participants.
	//
	// To begin a chat, you must create a Chat with at least one recipient handle.
	// Including multiple handles creates a group chat.
	//
	// When creating a chat, the `from` field specifies which of your authorized phone
	// numbers the message originates from. Your authentication token grants access to
	// one or more phone numbers, but the `from` field determines the actual sender.
	//
	// **Handle Format:**
	//
	//   - Handles can be phone numbers or email addresses
	//   - Phone numbers MUST be in E.164 format (starting with +)
	//   - Phone format: `+[country code][subscriber number]`
	//   - Example phone: `+12223334444` (US), `+442071234567` (UK), `+81312345678`
	//     (Japan)
	//   - Example email: `user@example.com`
	//   - No spaces, dashes, or parentheses in phone numbers
	Background ChatBackgroundService
}

// NewChatService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewChatService(opts ...option.RequestOption) (r ChatService) {
	r = ChatService{}
	r.Options = opts
	r.Participants = NewChatParticipantService(opts...)
	r.Typing = NewChatTypingService(opts...)
	r.Messages = NewChatMessageService(opts...)
	r.Location = NewChatLocationService(opts...)
	r.Polls = NewChatPollService(opts...)
	r.Background = NewChatBackgroundService(opts...)
	return
}

// Create a new chat with specified participants and send an initial message. The
// initial message is required when creating a chat.
//
// ## Message Effects
//
// You can add iMessage effects to make your messages more expressive. Effects are
// optional and can be either screen effects (full-screen animations) or bubble
// effects (message bubble animations).
//
// **Screen Effects:** `confetti`, `fireworks`, `lasers`, `sparkles`,
// `celebration`, `hearts`, `love`, `balloons`, `happy_birthday`, `echo`,
// `spotlight`
//
// **Bubble Effects:** `slam`, `loud`, `gentle`, `invisible`
//
// Only one effect type can be applied per message.
//
// ## Inline Text Decorations (iMessage only)
//
// Use the `text_decorations` array on a text part to apply styling and animations
// to character ranges.
//
// Each decoration specifies a `range: [start, end)` and exactly one of `style` or
// `animation`.
//
// **Styles:** `bold`, `italic`, `strikethrough`, `underline` **Animations:**
// `big`, `small`, `shake`, `nod`, `explode`, `ripple`, `bloom`, `jitter`
//
// ```json
//
//	{
//	  "type": "text",
//	  "value": "Hello world",
//	  "text_decorations": [
//	    { "range": [0, 5], "style": "bold" },
//	    { "range": [6, 11], "animation": "shake" }
//	  ]
//	}
//
// ```
//
// **Note:** Style ranges (bold, italic, etc.) may overlap, but animation ranges
// must not overlap with other animations or styles. Decorations render per
// recipient, not per message: in a group with both iMessage and SMS/RCS
// participants, iMessage recipients see the decorations and SMS/RCS recipients
// receive the same message as plain text.
//
// ## Inline Stickers (iMessage only)
//
// Use the `inline_stickers` array on a text part to place stickers inside the
// text. Each sticker replaces the characters in its `range: [start, end)` and
// takes its image from exactly one of `url` or `attachment_id` — an image uploaded
// with `POST /v3/attachments`.
//
// ```json
//
//	{
//	  "type": "text",
//	  "value": "Happy birthday 🎂! 🎉🎉",
//	  "inline_stickers": [
//	    {
//	      "range": [15, 17],
//	      "attachment_id": "550e8400-e29b-41d4-a716-446655440000"
//	    },
//	    {
//	      "range": [19, 21],
//	      "attachment_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7"
//	    },
//	    {
//	      "range": [21, 23],
//	      "attachment_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7"
//	    }
//	  ]
//	}
//
// ```
//
// **Note:** A sticker takes the place of the characters it covers, so they are
// hidden on iMessage: `"Sip cup"` with a sticker on `cup` reads "Sip [sticker]".
// Those characters are what SMS and RCS recipients receive (the stickers are
// dropped and `value` is sent as written) and what VoiceOver reads. To keep a word
// visible, give the sticker its own placeholder: `"Sip cup 🥤"` with the range on
// `🥤`. Up to 100 stickers and 10 different images per part; copies of one image
// count as one.
//
// ## First-Message Link Restriction
//
// To protect sender deliverability, the **first outbound message** of a new chat
// cannot be a link. The request is rejected with `400` (error code `1005`) when:
//
// - The message contains a `link` part (explicit rich-preview link), or
// - Any `text` part contains a URL, or
// - The `subject` contains a URL.
//
// This rule applies only to `POST /v3/chats`. Follow-up messages on an existing
// chat (`POST /v3/chats/{chatId}/messages`) are not subject to this restriction.
//
// ## Reusing an Existing Chat
//
// Chats are keyed on the `from` line plus the exact set of `to` handles. Repeating
// this request with the same `from` and `to` returns the **existing** chat and
// sends the message into it instead of starting a second conversation.
//
// A group chat that has a `display_name` is excluded from that matching. To run
// several parallel groups over the same participants, name each one with
// `PUT /v3/chats/{chatId}` before creating the next: the following
// `POST /v3/chats` with the same `to` then returns a new, separate `chat_id`. Two
// other cases also produce a new chat instead of reusing one — the participant set
// changed (a participant was added or removed), or the `from` line left the group.
//
// Whenever the response is a new chat, the first-message rules above apply to that
// request: no link in the first message, and no `reply_to` or message effect. To
// send into a chat you already know, use `POST /v3/chats/{chatId}/messages` with
// its `chat_id`.
func (r *ChatService) New(ctx context.Context, body ChatNewParams, opts ...option.RequestOption) (res *ChatNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v3/chats"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a chat by its unique identifier.
func (r *ChatService) Get(ctx context.Context, chatID string, opts ...option.RequestOption) (res *Chat, err error) {
	opts = slices.Concat(r.Options, opts)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/chats/%s", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update chat properties such as display name and group chat icon. Send
// `group_chat_icon: ""` to remove the group chat icon.
//
// Listen for `chat.group_name_updated`, `chat.group_icon_updated`,
// `chat.group_name_update_failed`, or `chat.group_icon_update_failed` webhook
// events to confirm the outcome.
func (r *ChatService) Update(ctx context.Context, chatID string, body ChatUpdateParams, opts ...option.RequestOption) (res *ChatUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/chats/%s", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Removes your phone number from a group chat. Once you leave, you will no longer
// receive messages from the group and all interaction endpoints (send message,
// typing, mark read, etc.) will return 409.
//
// A `participant.removed` webhook will fire once the leave has been processed.
//
// **Supported**
//
// - iMessage group chats with 4 or more active participants (including yourself)
//
// **Not supported**
//
// - DM (1-on-1) chats — use the chat directly to continue the conversation
func (r *ChatService) LeaveChat(ctx context.Context, chatID string, opts ...option.RequestOption) (res *ChatLeaveChatResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/chats/%s/leave", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Retrieves a paginated list of chats for the authenticated partner.
//
// **Filtering:**
//
//   - If `from` is provided, returns chats for that specific phone number
//   - If `from` is omitted, returns chats across all phone numbers owned by the
//     partner
//   - If `to` is provided, only returns chats where the specified handle is a
//     participant
//
// **Pagination:**
//
// - Use `limit` to control page size (default: 20, max: 100)
// - The response includes `next_cursor` for fetching the next page
// - When `next_cursor` is `null`, there are no more results to fetch
// - Pass the `next_cursor` value as the `cursor` parameter for the next request
//
// **Example pagination flow:**
//
// 1. First request: `GET /v3/chats?from=%2B12223334444&limit=20`
// 2. Response includes `next_cursor: "20"` (more results exist)
// 3. Next request: `GET /v3/chats?from=%2B12223334444&limit=20&cursor=20`
// 4. Response includes `next_cursor: null` (no more results)
func (r *ChatService) ListChats(ctx context.Context, query ChatListChatsParams, opts ...option.RequestOption) (res *pagination.ListChatsPagination[Chat], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v3/chats"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Retrieves a paginated list of chats for the authenticated partner.
//
// **Filtering:**
//
//   - If `from` is provided, returns chats for that specific phone number
//   - If `from` is omitted, returns chats across all phone numbers owned by the
//     partner
//   - If `to` is provided, only returns chats where the specified handle is a
//     participant
//
// **Pagination:**
//
// - Use `limit` to control page size (default: 20, max: 100)
// - The response includes `next_cursor` for fetching the next page
// - When `next_cursor` is `null`, there are no more results to fetch
// - Pass the `next_cursor` value as the `cursor` parameter for the next request
//
// **Example pagination flow:**
//
// 1. First request: `GET /v3/chats?from=%2B12223334444&limit=20`
// 2. Response includes `next_cursor: "20"` (more results exist)
// 3. Next request: `GET /v3/chats?from=%2B12223334444&limit=20&cursor=20`
// 4. Response includes `next_cursor: null` (no more results)
func (r *ChatService) ListChatsAutoPaging(ctx context.Context, query ChatListChatsParams, opts ...option.RequestOption) *pagination.ListChatsPaginationAutoPager[Chat] {
	return pagination.NewListChatsPaginationAutoPager(r.ListChats(ctx, query, opts...))
}

// Mark all messages in a chat as read.
func (r *ChatService) MarkAsRead(ctx context.Context, chatID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return err
	}
	path := fmt.Sprintf("v3/chats/%s/read", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Send an audio file as an **iMessage voice memo bubble** to all participants in a
// chat. Voice memos appear with iMessage's native inline playback UI, unlike
// regular audio attachments sent via media parts which appear as downloadable
// files.
//
// **Supported audio formats:**
//
// - MP3 (audio/mpeg)
// - M4A (audio/x-m4a, audio/mp4)
// - AAC (audio/aac)
// - CAF (audio/x-caf) - Core Audio Format
// - WAV (audio/wav)
// - AIFF (audio/aiff, audio/x-aiff)
// - AMR (audio/amr)
func (r *ChatService) SendVoicememo(ctx context.Context, chatID string, body ChatSendVoicememoParams, opts ...option.RequestOption) (res *ChatSendVoicememoResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/chats/%s/voicememo", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Share your contact information (Name and Photo Sharing) with a chat.
//
// **Note:** A contact card must be configured before sharing. You can set up your
// contact card via the [Contact Card API](#tag/Contact-Card) or on the
// [Linq dashboard](https://dashboard.linqapp.com/contact-cards). If the sending
// line has no active contact card, the request is rejected with `404` (error code
// `2012`, "Contact card not found").
//
// On an RCS line the card is sent into the chat as a `.vcf` contact attachment, an
// ordinary outbound message that produces the usual message webhooks.
//
// Rate limited per chat: at most 1 share per chat every 5 minutes.
func (r *ChatService) ShareContactCard(ctx context.Context, chatID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if chatID == "" {
		err = errors.New("missing required chatId parameter")
		return err
	}
	path := fmt.Sprintf("v3/chats/%s/share_contact_card", chatID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

type Chat struct {
	// Unique identifier for the chat
	ID string `json:"id" api:"required" format:"uuid"`
	// When the chat was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Display name for the chat. Defaults to a comma-separated list of recipient
	// handles. Can be updated for group chats.
	DisplayName string `json:"display_name" api:"required"`
	// List of chat participants with full handle details. Always contains at least two
	// handles (your phone number and the other participant).
	Handles []shared.ChatHandle `json:"handles" api:"required"`
	// **[BETA]** Current health for a chat. Always present — chats start at `HEALTHY`
	// and may shift based on engagement and delivery signals on the conversation. Many
	// `AT_RISK` or `CRITICAL` chats on a single line increase the risk of line
	// flagging.
	//
	// Switch on `status` to surface chat and line health in your UI — the enum is the
	// long-term contract. Each status carries a `doc_url` that deep-links to the
	// relevant section of the Chat Health guide. To gate a send, act on the response
	// rather than the status: a `403` is the authoritative answer.
	//
	// See the [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what
	// each status means and how to react.
	HealthStatus ChatHealthStatus `json:"health_status" api:"required"`
	// **DEPRECATED:** This field is deprecated and will be removed in a future API
	// version.
	//
	// Deprecated: is_archived is no longer a useful signal
	IsArchived bool `json:"is_archived" api:"required"`
	// Whether this is a group chat
	IsGroup bool `json:"is_group" api:"required"`
	// When the chat was last updated
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// URL of the group chat icon. Only set for group chats that have an icon; `null`
	// otherwise.
	GroupChatIcon string `json:"group_chat_icon" api:"nullable" format:"uri"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		DisplayName   respjson.Field
		Handles       respjson.Field
		HealthStatus  respjson.Field
		IsArchived    respjson.Field
		IsGroup       respjson.Field
		UpdatedAt     respjson.Field
		GroupChatIcon respjson.Field
		Service       respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Chat) RawJSON() string { return r.JSON.raw }
func (r *Chat) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// **[BETA]** Current health for a chat. Always present — chats start at `HEALTHY`
// and may shift based on engagement and delivery signals on the conversation. Many
// `AT_RISK` or `CRITICAL` chats on a single line increase the risk of line
// flagging.
//
// Switch on `status` to surface chat and line health in your UI — the enum is the
// long-term contract. Each status carries a `doc_url` that deep-links to the
// relevant section of the Chat Health guide. To gate a send, act on the response
// rather than the status: a `403` is the authoritative answer.
//
// See the [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what
// each status means and how to react.
type ChatHealthStatus struct {
	// Deep-link to the relevant section of the Chat Health guide for this status.
	DocURL string `json:"doc_url" api:"required" format:"uri"`
	// Current health bucket for the chat. See the
	// [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what each
	// value means and how to react. `doc_url` deep-links to the relevant section.
	//
	// `OPTED_OUT` — the recipient sent `STOP`, `UNSUBSCRIBE`, `OPTOUT`, `CANCEL`,
	// `END`, or `QUIT`. The keyword must be the whole trimmed message, never part of a
	// longer one: `STOP` counts, `please stop` does not. Most keywords must match
	// exactly, including case. `OPT OUT` is the exception — it matches in any casing,
	// with or without the space or a hyphen, so `opt out`, `Opt-Out` and `optout` all
	// count. It clears as soon as they reply again: any later message from them that
	// is not itself an opt-out keyword opts them back in immediately — a reply in any
	// conversation with you counts, the same way the block does.
	//
	// `OPTED_OUT` marks only the conversation the keyword arrived in. The block below
	// is wider than the mark, so a conversation still reading `HEALTHY` can be blocked
	// as well — gate on the `403`, not on the status. Group threads are never marked
	// and are never blocked.
	//
	// Linq enforces this: while a recipient is opted out, every send to them is
	// rejected with `403` (error code `2024`) before the message is queued, across
	// every chat and every line on your account. Nothing is delivered, including a
	// final courtesy message — to send one, set `override_optout: true` on that single
	// request.
	//
	// Any of "HEALTHY", "AT_RISK", "CRITICAL", "OPTED_OUT".
	Status string `json:"status" api:"required"`
	// When this status last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DocURL      respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatHealthStatus) RawJSON() string { return r.JSON.raw }
func (r *ChatHealthStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A sticker image placed inside the text of a part, replacing the characters in
// `range`. Provide exactly one of `url` or `attachment_id`.
//
// The property Range is required.
type InlineStickerParam struct {
	// Character range `[start, end)` in the `value` string that the sticker replaces.
	// `start` is inclusive, `end` is exclusive. Those characters are hidden on
	// iMessage and sent as written on SMS and RCS. _Characters are measured as UTF-16
	// code units. Most characters count as 1; some emoji count as 2._
	Range []int64 `json:"range,omitzero" api:"required"`
	// Reference to a sticker image pre-uploaded via `POST /v3/attachments`.
	//
	// Exactly one of `url` or `attachment_id` is required.
	AttachmentID param.Opt[string] `json:"attachment_id,omitzero" format:"uuid"`
	// Linq attachment URL of the sticker image — the `download_url` returned by
	// `POST /v3/attachments`.
	//
	// The image must already be stored with us. To use an image from elsewhere, upload
	// it with `POST /v3/attachments` first and pass `attachment_id`.
	//
	// Exactly one of `url` or `attachment_id` is required.
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	paramObj
}

func (r InlineStickerParam) MarshalJSON() (data []byte, err error) {
	type shadow InlineStickerParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *InlineStickerParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Type, Value are required.
type LinkPartParam struct {
	// Indicates this is a rich link preview part
	//
	// Any of "link".
	Type LinkPartType `json:"type,omitzero" api:"required"`
	// URL to send with a rich link preview. The recipient will see an inline card with
	// the page's title, description, and preview image (when available).
	//
	// A `link` part must be the **only** part in the message. To send a URL as plain
	// text (no preview card), use a `text` part instead.
	Value string `json:"value" api:"required" format:"uri"`
	paramObj
}

func (r LinkPartParam) MarshalJSON() (data []byte, err error) {
	type shadow LinkPartParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *LinkPartParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a rich link preview part
type LinkPartType string

const (
	LinkPartTypeLink LinkPartType = "link"
)

// The property Type is required.
type MediaPartParam struct {
	// Indicates this is a media attachment part
	//
	// Any of "media".
	Type MediaPartType `json:"type,omitzero" api:"required"`
	// Reference to a file pre-uploaded via `POST /v3/attachments` (optional). The file
	// is already stored, so sends using this ID skip the download step — useful when
	// sending the same file to many recipients.
	//
	// Either `url` or `attachment_id` must be provided, but not both.
	AttachmentID param.Opt[string] `json:"attachment_id,omitzero" format:"uuid"`
	// Send this image as a **sticker** rather than a photo. The recipient can peel it
	// off and place it on any message in the conversation, and it renders without a
	// bubble.
	//
	// An ordinary photo is cut out automatically — the subject is lifted from its
	// background. An image that has already been cut out is sent as-is. If no subject
	// can be found, the image sends as an ordinary photo.
	//
	// A GIF with a transparent background sends as an animated sticker, in the shape
	// of the file. A GIF with a solid background has its subject cut out and sends as
	// a still; if no subject is found, it sends as-is.
	//
	// **iMessage only.** On SMS/RCS the flag is ignored and the image sends as a
	// photo.
	//
	// Stickers can be combined with a `text` part in the same message; the text
	// arrives as its own bubble. To place a sticker _onto_ an existing message
	// instead, use `POST /v3/messages/{messageId}/reactions` with `type: "sticker"`.
	Sticker param.Opt[bool] `json:"sticker,omitzero"`
	// Any publicly accessible HTTPS URL to the media file. The server downloads and
	// sends the file automatically — no pre-upload step required.
	//
	// **Size limit:** 10MB maximum for URL-based downloads. For larger files (up to
	// 100MB), use the pre-upload flow: `POST /v3/attachments` to get a presigned URL,
	// upload directly, then reference by `attachment_id`.
	//
	// **Requirements:**
	//
	//   - URL must use HTTPS
	//   - File content must be a supported format (the server validates the actual file
	//     content)
	//
	// **Supported formats:**
	//
	//   - Images: .jpg, .jpeg, .png, .gif, .heic, .heif, .tif, .tiff, .bmp
	//   - Videos: .mp4, .mov, .m4v, .mpeg, .mpg, .3gp
	//   - Audio: .m4a, .mp3, .aac, .caf, .wav, .aiff, .amr
	//   - Documents: .pdf, .txt, .rtf, .csv, .doc, .docx, .xls, .xlsx, .ppt, .pptx,
	//     .pages, .numbers, .key, .epub, .zip, .html, .htm
	//   - Contact & Calendar: .vcf, .ics
	//
	// **Tip:** Audio sent here appears as a regular file attachment. To send audio as
	// an iMessage voice memo bubble (with inline playback), use
	// `/v3/chats/{chatId}/voicememo`. For repeated sends of the same file, use
	// `attachment_id` to avoid redundant downloads.
	//
	// Either `url` or `attachment_id` must be provided, but not both.
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	paramObj
}

func (r MediaPartParam) MarshalJSON() (data []byte, err error) {
	type shadow MediaPartParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MediaPartParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a media attachment part
type MediaPartType string

const (
	MediaPartTypeMedia MediaPartType = "media"
)

// Message content container. Groups all message-related fields together,
// separating the "what" (message content) from the "where" (routing fields like
// from/to).
//
// A message carries EITHER `parts` — text and attachments, which compose into one
// bubble — or a single `experience` invocation, which renders an experience inside
// Linq's iMessage app. Never both: an app card is the whole message (Apple's
// `MSMessage` cannot coexist with text), so copy and a card are two sends, not
// one.
type MessageContentParam struct {
	// Supported for backward compatibility. Use the `Idempotency-Key` header in new
	// code. If both are set, this key is used.
	//
	// Prevents duplicate sends of the same message. Reusing the key of a message that
	// failed sends it again. Reusing a key whose message was deleted — or was an
	// ephemeral message that has since expired — returns 404; the message is never
	// resent.
	IdempotencyKey param.Opt[string] `json:"idempotency_key,omitzero"`
	// Optional subject line, shown in bold above the message text. Supported on
	// iMessage and MMS only; SMS has no subject, so it is sent as MMS. **RCS does not
	// support a subject**: on RCS it is merged into the text as its first line, not
	// shown as a subject. Requires at least one `text` part; a subject with only media
	// is rejected with `400`.
	Subject param.Opt[string] `json:"subject,omitzero"`
	// iMessage effect to apply to this message (screen or bubble effect)
	Effect MessageEffectParam `json:"effect,omitzero"`
	// Invokes an action on an experience — a third party that renders inside Linq's
	// iMessage app. Linq resolves the recipient's connection, mints any session the
	// action needs, composes the card and sends it; none of that is visible to you.
	//
	// Call `GET /v3/experiences/{experience}` for the actions you may invoke and the
	// fields each accepts.
	Experience MessageContentExperienceParam `json:"experience,omitzero"`
	// Array of message parts. Each part can be text, media, or link. Parts are
	// displayed in order. Text and media can be mixed freely, but a `link` part must
	// be the only part in the message.
	//
	// **Rich Link Previews:**
	//
	// - Use a `link` part to send a URL with a rich preview card
	// - A `link` part must be the **only** part in the message
	// - To send a URL as plain text (no preview), use a `text` part instead
	//
	// **App Clip Payment Cards:**
	//
	//   - Use an `app_clip` part to send a Linq checkout link as an Apple Pay App Clip
	//     card (the payment preview with the Open button)
	//   - An `app_clip` part must be the **only** part in the message
	//   - iMessage-only: unlike `link`, it never downgrades to SMS/RCS — the send fails
	//     instead of delivering a bare URL
	//
	// **Supported Media:**
	//
	//   - Images: .jpg, .jpeg, .png, .gif, .heic, .heif, .tif, .tiff, .bmp
	//   - Videos: .mp4, .mov, .m4v, .mpeg, .mpg, .3gp
	//   - Audio: .m4a, .mp3, .aac, .caf, .wav, .aiff, .amr
	//   - Documents: .pdf, .txt, .rtf, .csv, .doc, .docx, .xls, .xlsx, .ppt, .pptx,
	//     .pages, .numbers, .key, .epub, .zip, .html, .htm
	//   - Contact & Calendar: .vcf, .ics
	//
	// **Audio:**
	//
	//   - Audio files (.m4a, .mp3, .aac, .caf, .wav, .aiff, .amr) are fully supported as
	//     media parts
	//   - To send audio as an **iMessage voice memo bubble** (inline playback UI), use
	//     the dedicated `/v3/chats/{chatId}/voicememo` endpoint instead
	//
	// **Media over SMS/RCS:**
	//
	//   - A message with media and any other part reaches the recipient as one message
	//     per part, in order. Text is its own message.
	//   - It stays one message to you: `message.sent`, `message.delivered` and
	//     `message.read` each cover every part, and `message.delivered` means every part
	//     arrived.
	//   - Each part goes out once the one before it arrives, so `message.delivered` can
	//     come several seconds after `message.sent`.
	//   - A message you send to the chat right after one with media waits until the
	//     media arrives, for up to 15 seconds. After several large photos it can still
	//     land between them.
	//   - If a part fails, `message.failed` can come after `message.sent`, and the parts
	//     before it may already have arrived. Retry with the same idempotency key to
	//     send only the rest; a new key sends every part again.
	//   - A failed message whose parts arrive later can still get `message.delivered`.
	//   - A reaction or reply to one part returns `409` until that part has gone out.
	//     Retry after `message.delivered` (in a group chat, a few seconds after
	//     `message.sent`).
	//
	// **Validation Rules:**
	//
	//   - A `link` part must be the **only** part in the message. It cannot be combined
	//     with text or media parts.
	//   - An `app_clip` part must be the **only** part in the message. Its `value` must
	//     be a Linq checkout link (e.g. from `POST /v3/payment_requests`); any other URL
	//     is rejected.
	//   - Consecutive text parts are not allowed. Text parts must be separated by media
	//     parts. For example, [text, text] is invalid, but [text, media, text] is valid.
	//   - Maximum of **100 parts** total.
	//   - Media parts using a public `url` (downloaded by the server on send) are capped
	//     at **40**. Parts using `attachment_id` or presigned URLs are exempt from this
	//     sub-limit. For bulk media sends exceeding 40 files, pre-upload via
	//     `POST /v3/attachments` and reference by `attachment_id` or `download_url`.
	Parts []MessageContentPartUnionParam `json:"parts,omitzero"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	//
	// Deprecated: deprecated
	PreferredService shared.ServiceType `json:"preferred_service,omitzero"`
	// Reply to another message to create a threaded conversation
	ReplyTo ReplyToParam `json:"reply_to,omitzero"`
	paramObj
}

func (r MessageContentParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Invokes an action on an experience — a third party that renders inside Linq's
// iMessage app. Linq resolves the recipient's connection, mints any session the
// action needs, composes the card and sends it; none of that is visible to you.
//
// Call `GET /v3/experiences/{experience}` for the actions you may invoke and the
// fields each accepts.
//
// The properties Action, Name are required.
type MessageContentExperienceParam struct {
	// Which of its actions, e.g. `attach_card`.
	Action string `json:"action" api:"required"`
	// The experience to invoke, e.g. `agentcard` or `agentpay`.
	Name string `json:"name" api:"required"`
	// Values for the fields this action exposes. Keys are exactly the field names
	// listed for the action — no mapping, no nesting.
	//
	// Display copy only, except a `url`-type field — that value sets the destination,
	// and must be an absolute `https` URL.
	//
	// Some fields are read rather than sent: `agentpay`'s `request_payment` takes only
	// a `checkout_url` and resolves the amount and reason from that payment request
	// itself, so the card cannot state a figure the checkout will not charge.
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r MessageContentExperienceParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentExperienceParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentExperienceParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type MessageContentPartUnionParam struct {
	OfText        *TextPartParam                      `json:",omitzero,inline"`
	OfMedia       *MediaPartParam                     `json:",omitzero,inline"`
	OfLink        *LinkPartParam                      `json:",omitzero,inline"`
	OfIMessageApp *MessageContentPartIMessageAppParam `json:",omitzero,inline"`
	OfAppClip     *MessageContentPartAppClipParam     `json:",omitzero,inline"`
	paramUnion
}

func (u MessageContentPartUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfText,
		u.OfMedia,
		u.OfLink,
		u.OfIMessageApp,
		u.OfAppClip)
}
func (u *MessageContentPartUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func init() {
	apijson.RegisterUnion[MessageContentPartUnionParam](
		"type",
		apijson.Discriminator[TextPartParam]("text"),
		apijson.Discriminator[MediaPartParam]("media"),
		apijson.Discriminator[LinkPartParam]("link"),
		apijson.Discriminator[MessageContentPartIMessageAppParam]("imessage_app"),
		apijson.Discriminator[MessageContentPartAppClipParam]("app_clip"),
	)
}

// An iMessage app card, backed by a Messages app extension. iMessage only — an
// `imessage_app` part must be the **only** part in the message and is never
// delivered over SMS/RCS. See the IMessageAppServiceUnsupported (2018) and
// RecipientUnsupportedMessageType (4005) error codes.
//
// The properties App, Layout, Type are required.
type MessageContentPartIMessageAppParam struct {
	// Identifies the iMessage app (Messages app extension) that backs the card.
	App MessageContentPartIMessageAppAppParam `json:"app,omitzero" api:"required"`
	// Visible layout of the card. At least one of `caption`, `subcaption`,
	// `trailing_caption`, `trailing_subcaption`, or `image_url` must be set, otherwise
	// the card renders as an empty bubble.
	//
	// `image_url` displays a preview image at the top of the card. The image renders
	// on the recipient's card whether or not they have your app installed. The small
	// icon beside the caption is the app's own icon and is not settable here.
	//
	// `* Note - requires a trusted chat w/ inbound activity`
	//
	// `image_title` and `image_subtitle` render as text overlaid on the image (title
	// bold, subtitle beneath it). They only appear when `image_url` is set — without
	// an image there is nothing to overlay — so setting either without `image_url` is
	// rejected.
	Layout MessageContentPartIMessageAppLayoutParam `json:"layout,omitzero" api:"required"`
	// Text shown on surfaces that cannot render the card (notifications, lock screen).
	// Defaults to the caption when omitted.
	FallbackText param.Opt[string] `json:"fallback_text,omitzero"`
	// Whether the card renders as your app's interactive balloon for recipients who
	// have your iMessage app installed. `true` (default) lets your installed extension
	// draw its live, interactive view for those recipients; everyone else sees the
	// static card built from `layout`. `false` always shows the static `layout` card,
	// even to recipients who have the app installed. Recipients without your app
	// always see the static card regardless of this flag.
	Interactive param.Opt[bool] `json:"interactive,omitzero"`
	// URL the recipient's app opens when they tap the card. Either an absolute
	// `https://` URL (capped at 2048 characters) or a `data:` URL carrying inline app
	// state, e.g. a game's encoded state (capped at 16384 characters).
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	// Indicates this is an iMessage app card part.
	//
	// This field can be elided, and will marshal its zero value as "imessage_app".
	Type constant.IMessageApp `json:"type" default:"imessage_app"`
	paramObj
}

func (r MessageContentPartIMessageAppParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentPartIMessageAppParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentPartIMessageAppParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the iMessage app (Messages app extension) that backs the card.
//
// The properties BundleID, Name, TeamID are required.
type MessageContentPartIMessageAppAppParam struct {
	// Bundle identifier of the Messages app extension. Must not contain `:`.
	BundleID string `json:"bundle_id" api:"required"`
	// Display name of the app, shown by Messages' fallback UI.
	Name string `json:"name" api:"required"`
	// The app's 10-character uppercase alphanumeric team identifier.
	TeamID string `json:"team_id" api:"required"`
	// The owning app's App Store id (optional). When set, recipients without the
	// iMessage app installed see a "Get the app" affordance.
	AppStoreID param.Opt[int64] `json:"app_store_id,omitzero"`
	paramObj
}

func (r MessageContentPartIMessageAppAppParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentPartIMessageAppAppParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentPartIMessageAppAppParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Visible layout of the card. At least one of `caption`, `subcaption`,
// `trailing_caption`, `trailing_subcaption`, or `image_url` must be set, otherwise
// the card renders as an empty bubble.
//
// `image_url` displays a preview image at the top of the card. The image renders
// on the recipient's card whether or not they have your app installed. The small
// icon beside the caption is the app's own icon and is not settable here.
//
// `* Note - requires a trusted chat w/ inbound activity`
//
// `image_title` and `image_subtitle` render as text overlaid on the image (title
// bold, subtitle beneath it). They only appear when `image_url` is set — without
// an image there is nothing to overlay — so setting either without `image_url` is
// rejected.
type MessageContentPartIMessageAppLayoutParam struct {
	// Primary label, top-left and bold.
	Caption param.Opt[string] `json:"caption,omitzero"`
	// Text shown below `image_title`, overlaid on the card image. Requires
	// `image_url`.
	ImageSubtitle param.Opt[string] `json:"image_subtitle,omitzero"`
	// Bold text overlaid on the card image. Requires `image_url` (rejected without
	// it).
	ImageTitle param.Opt[string] `json:"image_title,omitzero"`
	// URL of an image (JPEG, PNG, HEIF, or WebP) to display as the card's preview
	// image; an unreachable or non-image URL returns a validation error. Renders for
	// all recipients regardless of whether they have the app. Note - requires a
	// trusted chat w/ inbound activity. In responses, this is the re-hosted
	// `cdn.linqapp.com` copy of the image you supplied, not your original URL.
	ImageURL param.Opt[string] `json:"image_url,omitzero" format:"uri"`
	// Secondary label, below `caption` on the left.
	Subcaption param.Opt[string] `json:"subcaption,omitzero"`
	// Label shown top-right.
	TrailingCaption param.Opt[string] `json:"trailing_caption,omitzero"`
	// Label shown below `trailing_caption`, on the right.
	TrailingSubcaption param.Opt[string] `json:"trailing_subcaption,omitzero"`
	paramObj
}

func (r MessageContentPartIMessageAppLayoutParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentPartIMessageAppLayoutParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentPartIMessageAppLayoutParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Sends a **registered App Clip** — not only Linq's Apple Pay checkout, but any
// partner's own App Clip. `caption` is optional.
//
// An `app_clip` part must be the **only** part in the message.
//
// **iMessage only**, and it never downgrades. A `service_preference` of `sms` or
// `rcs` is rejected (`AppClipServiceUnsupported`, 2028). A recipient who can't
// receive it fails the send rather than being sent a plain link in its place.
//
// The properties Type, Value are required.
type MessageContentPartAppClipParam struct {
	// An https link whose page is a registered App Clip — Linq's checkout link (e.g.
	// the `checkout_url` from `POST /v3/payment_requests`) or a partner's own App Clip
	// URL. A URL that doesn't resolve to a sendable App Clip page is rejected.
	Value string `json:"value" api:"required" format:"uri"`
	// Optional caption for the card's **Open** button row. Omit it and the card uses
	// the App Clip's own default (`Tap open`). Set it to override that with your own
	// short call to action.
	Caption param.Opt[string] `json:"caption,omitzero"`
	// Indicates this is an App Clip card
	//
	// This field can be elided, and will marshal its zero value as "app_clip".
	Type constant.AppClip `json:"type" default:"app_clip"`
	paramObj
}

func (r MessageContentPartAppClipParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageContentPartAppClipParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageContentPartAppClipParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Type, Value are required.
type TextPartParam struct {
	// Indicates this is a text message part
	//
	// Any of "text".
	Type TextPartType `json:"type,omitzero" api:"required"`
	// The text content of the message. This value is sent as-is with no parsing or
	// transformation — Markdown syntax will be delivered as plain text. Use
	// `text_decorations` to apply inline formatting and animations (iMessage only).
	Value string `json:"value" api:"required"`
	// Mention a chat participant. Group chats only — sending a mention to a direct
	// chat is rejected with `409` / `2023`. The chat's service is not a constraint: a
	// mention is accepted in any group, including one with SMS/RCS participants.
	//
	// Set to their handle — E.164 phone number or Apple ID email. `value` is the
	// display text; use the bare name (`"Juan"`, not `"@Juan"`). By default the entire
	// `value` renders as the mention; use `mention_range` to highlight only part of
	// it.
	//
	// Rendering is per recipient, not per message. iMessage recipients see the mention
	// highlighted and are notified even if they have muted the chat. SMS and RCS
	// recipients receive the same message as plain text — no highlight, and no mute
	// override. One send, two experiences.
	//
	// A mention part can also carry `text_decorations` (e.g. the mention on `"Kevin"`
	// and bold on `"today"` in `"Kevin, the report is due today"`). A decoration
	// cannot overlap the mention, which is `mention_range` or the entire `value`
	// without it; iMessage drops the mention under a decoration. It cannot be combined
	// with `inline_stickers`.
	Mention param.Opt[string] `json:"mention,omitzero"`
	// Optional stickers placed inside the text, in the line with the words (iMessage
	// only).
	//
	// Each sticker replaces the characters in its `range` `[start, end)` of `value`,
	// and takes its image from exactly one of `url` or `attachment_id` — an image
	// uploaded with `POST /v3/attachments`. The characters a sticker covers are hidden
	// on iMessage and are what SMS and RCS recipients receive and VoiceOver reads, so
	// cover something that stands in for the sticker (`"🎂"`, `"[cake]"`). To keep a
	// word visible, give the sticker its own placeholder: `"Sip cup 🥤"` with the
	// range on `🥤`.
	//
	// Up to 100 stickers and 10 different images per part. Copies of one image count
	// as one: twenty copies of one sticker use one of the 10. An animated image
	// arrives as a still.
	//
	// Stickers cannot overlap each other or a `text_decorations` range, cannot split a
	// character, and cannot be combined with `mention`.
	//
	// _Characters are measured as UTF-16 code units. Most characters count as 1; some
	// emoji count as 2._
	//
	// **Note:** on SMS and RCS the stickers are dropped and `value` is sent as plain
	// text.
	InlineStickers []InlineStickerParam `json:"inline_stickers,omitzero"`
	// Optional character range `[start, end)` in `value` that renders as the `mention`
	// highlight (e.g. just the name in `"Hey Kevin, can you look at this?"`). Requires
	// `mention`. Without it, the entire `value` is highlighted. `start` is inclusive,
	// `end` is exclusive. _Characters are measured as UTF-16 code units. Most
	// characters count as 1; some emoji count as 2._
	//
	// Applies to iMessage recipients only, matching `mention` — SMS and RCS recipients
	// receive the text with no highlight.
	MentionRange []int64 `json:"mention_range,omitzero"`
	// Optional array of text decorations applied to character ranges in the `value`
	// field (iMessage only).
	//
	// Each decoration specifies a character range `[start, end)` and exactly one of
	// `style` or `animation`.
	//
	// **Styles:** `bold`, `italic`, `strikethrough`, `underline` **Animations:**
	// `big`, `small`, `shake`, `nod`, `explode`, `ripple`, `bloom`, `jitter`
	//
	// Style ranges may overlap (e.g. bold + italic on the same text), but animation
	// ranges must not overlap with other animations or styles.
	//
	// _Characters are measured as UTF-16 code units. Most characters count as 1; some
	// emoji count as 2._
	//
	// **Note:** decorations render per recipient, not per message. In a group
	// containing both iMessage and SMS/RCS participants, iMessage recipients see the
	// decorations and SMS/RCS recipients receive the same message as plain text.
	TextDecorations []shared.TextDecorationParam `json:"text_decorations,omitzero"`
	paramObj
}

func (r TextPartParam) MarshalJSON() (data []byte, err error) {
	type shadow TextPartParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TextPartParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a text message part
type TextPartType string

const (
	TextPartTypeText TextPartType = "text"
)

// Response for creating a new chat with an initial message
type ChatNewResponse struct {
	Chat ChatNewResponseChat `json:"chat" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Chat        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ChatNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatNewResponseChat struct {
	// Unique identifier for the created chat (UUID)
	ID string `json:"id" api:"required" format:"uuid"`
	// Display name for the chat. Defaults to a comma-separated list of recipient
	// handles. Can be updated for group chats.
	DisplayName string `json:"display_name" api:"required"`
	// List of participants in the chat. Always contains at least two handles (your
	// phone number and the other participant).
	Handles []shared.ChatHandle `json:"handles" api:"required"`
	// **[BETA]** Current health for a chat. Always present — chats start at `HEALTHY`
	// and may shift based on engagement and delivery signals on the conversation. Many
	// `AT_RISK` or `CRITICAL` chats on a single line increase the risk of line
	// flagging.
	//
	// Switch on `status` to surface chat and line health in your UI — the enum is the
	// long-term contract. Each status carries a `doc_url` that deep-links to the
	// relevant section of the Chat Health guide. To gate a send, act on the response
	// rather than the status: a `403` is the authoritative answer.
	//
	// See the [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what
	// each status means and how to react.
	HealthStatus ChatNewResponseChatHealthStatus `json:"health_status" api:"required"`
	// Whether this is a group chat
	IsGroup bool `json:"is_group" api:"required"`
	// A message that was sent (used in CreateChat and SendMessage responses)
	Message SentMessage `json:"message" api:"required"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		DisplayName  respjson.Field
		Handles      respjson.Field
		HealthStatus respjson.Field
		IsGroup      respjson.Field
		Message      respjson.Field
		Service      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatNewResponseChat) RawJSON() string { return r.JSON.raw }
func (r *ChatNewResponseChat) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// **[BETA]** Current health for a chat. Always present — chats start at `HEALTHY`
// and may shift based on engagement and delivery signals on the conversation. Many
// `AT_RISK` or `CRITICAL` chats on a single line increase the risk of line
// flagging.
//
// Switch on `status` to surface chat and line health in your UI — the enum is the
// long-term contract. Each status carries a `doc_url` that deep-links to the
// relevant section of the Chat Health guide. To gate a send, act on the response
// rather than the status: a `403` is the authoritative answer.
//
// See the [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what
// each status means and how to react.
type ChatNewResponseChatHealthStatus struct {
	// Deep-link to the relevant section of the Chat Health guide for this status.
	DocURL string `json:"doc_url" api:"required" format:"uri"`
	// Current health bucket for the chat. See the
	// [Chat Health guide](/channel/imessage/guides/chats/chat-health) for what each
	// value means and how to react. `doc_url` deep-links to the relevant section.
	//
	// `OPTED_OUT` — the recipient sent `STOP`, `UNSUBSCRIBE`, `OPTOUT`, `CANCEL`,
	// `END`, or `QUIT`. The keyword must be the whole trimmed message, never part of a
	// longer one: `STOP` counts, `please stop` does not. Most keywords must match
	// exactly, including case. `OPT OUT` is the exception — it matches in any casing,
	// with or without the space or a hyphen, so `opt out`, `Opt-Out` and `optout` all
	// count. It clears as soon as they reply again: any later message from them that
	// is not itself an opt-out keyword opts them back in immediately — a reply in any
	// conversation with you counts, the same way the block does.
	//
	// `OPTED_OUT` marks only the conversation the keyword arrived in. The block below
	// is wider than the mark, so a conversation still reading `HEALTHY` can be blocked
	// as well — gate on the `403`, not on the status. Group threads are never marked
	// and are never blocked.
	//
	// Linq enforces this: while a recipient is opted out, every send to them is
	// rejected with `403` (error code `2024`) before the message is queued, across
	// every chat and every line on your account. Nothing is delivered, including a
	// final courtesy message — to send one, set `override_optout: true` on that single
	// request.
	//
	// Any of "HEALTHY", "AT_RISK", "CRITICAL", "OPTED_OUT".
	Status string `json:"status" api:"required"`
	// When this status last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DocURL      respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatNewResponseChatHealthStatus) RawJSON() string { return r.JSON.raw }
func (r *ChatNewResponseChatHealthStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatUpdateResponse struct {
	ChatID string `json:"chat_id" format:"uuid"`
	Status string `json:"status"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChatID      respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ChatUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatLeaveChatResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
	TraceID string `json:"trace_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Status      respjson.Field
		TraceID     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatLeaveChatResponse) RawJSON() string { return r.JSON.raw }
func (r *ChatLeaveChatResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for sending a voice memo to a chat
type ChatSendVoicememoResponse struct {
	VoiceMemo ChatSendVoicememoResponseVoiceMemo `json:"voice_memo" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		VoiceMemo   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatSendVoicememoResponse) RawJSON() string { return r.JSON.raw }
func (r *ChatSendVoicememoResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatSendVoicememoResponseVoiceMemo struct {
	// Message identifier
	ID   string                                 `json:"id" api:"required" format:"uuid"`
	Chat ChatSendVoicememoResponseVoiceMemoChat `json:"chat" api:"required"`
	// When the voice memo was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Sender phone number
	From string `json:"from" api:"required"`
	// Current delivery status
	Status string `json:"status" api:"required"`
	// Recipient handles (phone numbers or email addresses)
	To        []string                                    `json:"to" api:"required"`
	VoiceMemo ChatSendVoicememoResponseVoiceMemoVoiceMemo `json:"voice_memo" api:"required"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Chat        respjson.Field
		CreatedAt   respjson.Field
		From        respjson.Field
		Status      respjson.Field
		To          respjson.Field
		VoiceMemo   respjson.Field
		Service     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatSendVoicememoResponseVoiceMemo) RawJSON() string { return r.JSON.raw }
func (r *ChatSendVoicememoResponseVoiceMemo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatSendVoicememoResponseVoiceMemoChat struct {
	// Chat identifier
	ID string `json:"id" api:"required" format:"uuid"`
	// Chat participants
	Handles []shared.ChatHandle `json:"handles" api:"required"`
	// Whether the chat is active
	IsActive bool `json:"is_active" api:"required"`
	// Whether this is a group chat
	IsGroup bool `json:"is_group" api:"required"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Handles     respjson.Field
		IsActive    respjson.Field
		IsGroup     respjson.Field
		Service     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatSendVoicememoResponseVoiceMemoChat) RawJSON() string { return r.JSON.raw }
func (r *ChatSendVoicememoResponseVoiceMemoChat) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatSendVoicememoResponseVoiceMemoVoiceMemo struct {
	// Attachment identifier
	ID string `json:"id" api:"required" format:"uuid"`
	// Original filename
	Filename string `json:"filename" api:"required"`
	// Audio MIME type
	MimeType string `json:"mime_type" api:"required"`
	// File size in bytes
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// CDN URL for downloading the voice memo
	URL string `json:"url" api:"required" format:"uri"`
	// Duration in milliseconds
	DurationMs int64 `json:"duration_ms" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Filename    respjson.Field
		MimeType    respjson.Field
		SizeBytes   respjson.Field
		URL         respjson.Field
		DurationMs  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatSendVoicememoResponseVoiceMemoVoiceMemo) RawJSON() string { return r.JSON.raw }
func (r *ChatSendVoicememoResponseVoiceMemoVoiceMemo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatNewParams struct {
	// Sender phone number in E.164 format. Must be a phone number that the
	// authenticated partner has permission to send from.
	From string `json:"from" api:"required"`
	// Message content container. Groups all message-related fields together,
	// separating the "what" (message content) from the "where" (routing fields like
	// from/to).
	//
	// A message carries EITHER `parts` — text and attachments, which compose into one
	// bubble — or a single `experience` invocation, which renders an experience inside
	// Linq's iMessage app. Never both: an app card is the whole message (Apple's
	// `MSMessage` cannot coexist with text), so copy and a card are two sends, not
	// one.
	Message MessageContentParam `json:"message,omitzero" api:"required"`
	// Array of recipient handles (phone numbers in E.164 format or email addresses).
	// For individual chats, provide one recipient. For group chats, provide multiple.
	To []string `json:"to,omitzero" api:"required"`
	// iMessage only. If the recipient has Do Not Disturb or another Focus on and the
	// message is delivered silently, alert them anyway (iMessage's "Notify Anyway").
	// Best effort: ignored for SMS and RCS, and a no-op when the recipient was already
	// notified.
	ForceNotify param.Opt[bool] `json:"force_notify,omitzero"`
	// Send even though the recipient asked you to stop (`403`, error code `2024`).
	// Applies to this request only: the opt-out stays in place, so the next send
	// without this flag is rejected again. Every override is recorded against your API
	// key.
	OverrideOptout param.Opt[bool] `json:"override_optout,omitzero"`
	paramObj
}

func (r ChatNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ChatNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChatNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatUpdateParams struct {
	// New display name for the chat (group chats only)
	DisplayName param.Opt[string] `json:"display_name,omitzero"`
	// URL of an image to set as the group chat icon (group chats only). Send an empty
	// string (`""`) to remove the current icon. The removal is confirmed by a
	// `chat.group_icon_updated` webhook with a null `new_value`.
	GroupChatIcon param.Opt[string] `json:"group_chat_icon,omitzero"`
	paramObj
}

func (r ChatUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ChatUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChatUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ChatListChatsParams struct {
	// Pagination cursor from the previous response's `next_cursor` field. Omit this
	// parameter for the first page of results.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Phone number to filter chats by. Returns chats made from this phone number. Must
	// be in E.164 format (e.g., `+13343284472`). The `+` is automatically URL-encoded
	// by HTTP clients. If omitted, returns chats across all phone numbers owned by the
	// partner.
	From param.Opt[string] `query:"from,omitzero" json:"-"`
	// Maximum number of chats to return per page
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter chats by a participant handle. Only returns chats where this handle is a
	// participant. Can be an E.164 phone number (e.g., `+13343284472`) or an email
	// address (e.g., `user@example.com`). For phone numbers, the `+` is automatically
	// URL-encoded by HTTP clients.
	To param.Opt[string] `query:"to,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ChatListChatsParams]'s query parameters as `url.Values`.
func (r ChatListChatsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ChatSendVoicememoParams struct {
	// Reference to a voice memo file pre-uploaded via `POST /v3/attachments`. The file
	// is already stored, so sends using this ID skip the download step.
	//
	// Either `voice_memo_url` or `attachment_id` must be provided, but not both.
	AttachmentID param.Opt[string] `json:"attachment_id,omitzero" format:"uuid"`
	// iMessage only. If the recipient has Do Not Disturb or another Focus on and the
	// voice memo is delivered silently, alert them anyway (iMessage's "Notify
	// Anyway"). Best effort: a no-op when the recipient was already notified.
	ForceNotify param.Opt[bool] `json:"force_notify,omitzero"`
	// Send even though the recipient asked you to stop (`403`, error code `2024`).
	// Applies to this request only: the opt-out stays in place, so the next send
	// without this flag is rejected again. Every override is recorded against your API
	// key.
	OverrideOptout param.Opt[bool] `json:"override_optout,omitzero"`
	// URL of the voice memo audio file. Must be a publicly accessible HTTPS URL.
	//
	// Either `voice_memo_url` or `attachment_id` must be provided, but not both.
	VoiceMemoURL param.Opt[string] `json:"voice_memo_url,omitzero" format:"uri"`
	paramObj
}

func (r ChatSendVoicememoParams) MarshalJSON() (data []byte, err error) {
	type shadow ChatSendVoicememoParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ChatSendVoicememoParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
