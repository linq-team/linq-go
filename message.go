// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package linqgo

import (
	"context"
	"encoding/json"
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
)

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
//
// MessageService contains methods and other services that help with interacting
// with the linq-api-v3 API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessageService] method instead.
type MessageService struct {
	Options []option.RequestOption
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
	Poll MessagePollService
}

// NewMessageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMessageService(opts ...option.RequestOption) (r MessageService) {
	r = MessageService{}
	r.Options = opts
	r.Poll = NewMessagePollService(opts...)
	return
}

// Send a message to one or more recipients **without supplying a `from` number**.
// Linq resolves both the sending line and the target chat for you, then returns
// exactly which line was used, which chat the message landed in, whether a new
// chat was created, and every resulting message id.
//
// This fuses "create chat" and "send message" behind a single message-centric
// resource. Provide only the recipients (`to`) and the `message`; the platform
// decides the rest.
//
// ## How the from-number and chat are chosen
//
//   - **Reuse** — if a chat with exactly these recipients already exists on a line
//     that can still send, the message is sent into that chat on its existing line
//     (`from_selection.reason = reused_active_chat`). The most-recently-active such
//     chat wins; chats stranded on flagged lines (e.g. by an earlier failover) are
//     skipped.
//   - **New** — if no such chat exists, a new chat is created on the best available
//     line (`from_selection.reason = new_best_number`).
//   - **Failover** — if matching chats exist but none is on a line that can send, a
//     **new** chat is created on a fresh best line and the flagged chat is abandoned
//     (`from_selection.reason = failover_flagged`, `previous_chat_id` set). If you
//     supply `continuation_message`, that text is sent as the single message INSTEAD
//     of `message` (useful as a fresh-number-appropriate opener). Exactly one
//     message is sent either way.
//
// Recipients (`to`) are an order-independent set: a single handle is a direct
// chat, multiple handles a group chat.
//
// ## Excluding lines
//
// `exclude_from` keeps specific lines out of **this** send's line pick. It only
// affects picking a line for a new chat — an existing chat is always reused on its
// own line, preferring a chat on a non-excluded line when the recipients have more
// than one. An exclusion never abandons a live chat or moves it to a new number,
// so if the only chat these recipients have is on an excluded line, that chat is
// still used. `from` tells you the line that was actually used.
//
// ## Choosing an iMessage or RCS line
//
// By default, an existing chat on any of your lines, `iMessage` or `RCS`, is
// reused before a new chat is opened. A new chat is opened only from your
// `iMessage` lines. If none of them can take the send, it returns `409`; it does
// not switch to an `RCS` line. If you have no `iMessage` lines, the new chat is
// opened from an `RCS` line.
//
// Set `line_type` to send only from lines with that message service, `iMessage` or
// `RCS`. An existing chat on one of those lines is still reused first. A chat on a
// line with the other message service is not, so the recipients may get a new chat
// from a different number (`from_selection.reason = new_best_number`). If no line
// with that message service is available, the send returns `409`; it never
// switches to the other message service's lines.
//
// `line_type` chooses the line, not how the message is delivered. An iMessage line
// can still send RCS or SMS to a recipient without iMessage.
//
// ## Differences from POST /v3/chats
//
//   - The first message **may contain a link** (including for a newly created chat).
//     Note: sending a link as the very first message on a freshly selected line can
//     elevate that line's flagging risk — it is allowed, not recommended.
//   - Voice memos are **not** supported here. To send an iMessage voice-memo bubble,
//     use `POST /v3/chats/{chatId}/voicememo` with a known chat id.
//
// ## Effects, decorations, inline stickers
//
// Set `message.effect` and per-part `text_decorations` and `inline_stickers`
// exactly as on the other send endpoints.
//
// Always responds `202 Accepted` — chat creation is incidental to the send.
func (r *MessageService) New(ctx context.Context, body MessageNewParams, opts ...option.RequestOption) (res *MessageNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v3/messages"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a specific message by its ID. This endpoint returns the full message
// details including text, attachments, reactions, and metadata.
func (r *MessageService) Get(ctx context.Context, messageID string, opts ...option.RequestOption) (res *Message, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Edit the text content of a specific part of a previously sent message.
//
// **Note:** A message can be edited up to 5 times, and only within 15 minutes of
// when it was originally sent. Editing a message sent with a `subject` is not
// supported; the request returns `400`.
func (r *MessageService) Update(ctx context.Context, messageID string, body MessageUpdateParams, opts ...option.RequestOption) (res *Message, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Deletes a message from the Linq API only. This does NOT unsend or remove the
// message from the actual chat — recipients will still see the message. Re-sending
// with a deleted message's idempotency key returns 404 — a deleted message is
// never resent.
func (r *MessageService) Delete(ctx context.Context, messageID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return err
	}
	path := fmt.Sprintf("v3/messages/%s", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Add or remove emoji reactions to messages. Reactions let users express their
// response to a message without sending a new message.
//
// **Supported Reactions:**
//
//   - love ❤️
//   - like 👍
//   - dislike 👎
//   - laugh 😂
//   - emphasize ‼️
//   - question ❓
//   - custom - any emoji or image as a tapback (use `custom_emoji` for an emoji, or
//     `url` / `attachment_id` for an image)
//   - sticker - an emoji or image peeled onto the message (use `emoji`, `url` or
//     `attachment_id`)
//
// **`custom` and `sticker` are different products.** A `custom` reaction is a
// tapback: the emoji sits in a small bubble on the corner of the message. A
// `sticker` is peeled onto the bubble itself, and can be dragged, resized and
// rotated. Both accept an emoji; they do not look alike.
//
// **Image tapbacks** are iMessage-only. Remove one with `operation: "remove"` and
// `type: "custom"`; no image is needed.
//
// **Stickers** are iMessage-only and cannot be removed, so `operation: "remove"`
// with `type: "sticker"` is rejected. Position, size and rotation are optional via
// `placement`, and can be changed afterwards with
// `PATCH /v3/messages/{messageId}/reactions/{reactionId}`. A GIF with a
// transparent background peels as an animated sticker, in the shape of the file. A
// GIF with a solid background has its subject cut out and peels as a still; if no
// subject is found, it peels as-is.
//
// **On RCS**, a standard tapback is sent as its emoji (`love` goes out as ❤️), and
// reactions from RCS recipients arrive as `custom` with the emoji in
// `custom_emoji`.
//
// **Polls** take stickers only. Any tapback on a poll message — standard or
// `custom` — is rejected with a 400.
func (r *MessageService) AddReaction(ctx context.Context, messageID string, body MessageAddReactionParams, opts ...option.RequestOption) (res *MessageAddReactionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/reactions", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve all messages in a conversation thread. Given any message ID in the
// thread, returns the originator message and all replies in chronological order.
//
// If the message is not part of a thread, returns just that single message.
//
// Supports pagination and configurable ordering.
func (r *MessageService) ListMessagesThread(ctx context.Context, messageID string, query MessageListMessagesThreadParams, opts ...option.RequestOption) (res *pagination.ListMessagesPagination[Message], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/thread", messageID)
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

// Retrieve all messages in a conversation thread. Given any message ID in the
// thread, returns the originator message and all replies in chronological order.
//
// If the message is not part of a thread, returns just that single message.
//
// Supports pagination and configurable ordering.
func (r *MessageService) ListMessagesThreadAutoPaging(ctx context.Context, messageID string, query MessageListMessagesThreadParams, opts ...option.RequestOption) *pagination.ListMessagesPaginationAutoPager[Message] {
	return pagination.NewListMessagesPaginationAutoPager(r.ListMessagesThread(ctx, messageID, query, opts...))
}

// Replaces a previously sent `imessage_app` card on the recipient's screen with
// new content, instead of posting a new bubble (like a game move redrawing the
// board).
//
// The update is delivered as a **new message** with its own id and delivery
// lifecycle (`message.sent` / `message.delivered` / `message.failed` webhooks fire
// for the new id). To update the card again, reference the message id returned by
// this call.
//
// Constraints:
//
//   - The referenced message must be an `imessage_app` card sent by you (`400`
//     otherwise — inbound cards cannot be updated).
//   - The referenced card must already be sent (`409` otherwise — retry after its
//     `message.sent` webhook, in both direct messages and group chats). An update
//     sent the instant that webhook arrives can still get one `409`; retry it.
//   - The app identity (`team_id`, `bundle_id`, name) is inherited from the original
//     card and cannot change; only `url`, `fallback_text`, and `layout` are
//     replaced.
//   - iMessage-only, like all app cards.
//   - Concurrent updates against the same card are not serialized server-side; the
//     last one delivered wins on the recipient's screen. Serialize updates by always
//     referencing the message id returned by the previous call.
func (r *MessageService) UpdateAppCard(ctx context.Context, messageID string, body MessageUpdateAppCardParams, opts ...option.RequestOption) (res *MessageUpdateAppCardResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if messageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/update", messageID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Move, resize or rotate a sticker that has already been peeled onto a message.
// The change is sent to every device in the conversation, exactly as dragging the
// sticker by hand would.
//
// Only stickers can be repositioned — a tapback has no placement, so a non-sticker
// `reactionId` is rejected. Any field omitted from `placement` keeps its current
// value.
//
// `reactionId` is the `id` from the reaction on the message, or from the
// `reaction.added` webhook. Stickers stack, so this id is what distinguishes one
// sticker from another on the same message.
//
// Stickers peeled before this endpoint existed cannot be moved: addressing one
// requires an identifier that was not recorded at the time, and it returns 404.
func (r *MessageService) UpdateStickerPlacement(ctx context.Context, reactionID string, params MessageUpdateStickerPlacementParams, opts ...option.RequestOption) (res *MessageUpdateStickerPlacementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.MessageID == "" {
		err = errors.New("missing required messageId parameter")
		return nil, err
	}
	if reactionID == "" {
		err = errors.New("missing required reactionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("v3/messages/%s/reactions/%s", params.MessageID, reactionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

type Message struct {
	// Unique identifier for the message
	ID string `json:"id" api:"required" format:"uuid"`
	// ID of the chat this message belongs to
	ChatID string `json:"chat_id" api:"required" format:"uuid"`
	// When the message was created
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Current delivery status of a message
	//
	// Any of "pending", "queued", "sent", "delivered", "received", "read", "failed".
	DeliveryStatus MessageDeliveryStatus `json:"delivery_status" api:"required"`
	// DEPRECATED: Use `delivery_status` instead (true when `delivery_status` is
	// `delivered` or `read`). Whether the message has been delivered.
	//
	// Deprecated: deprecated
	IsDelivered bool `json:"is_delivered" api:"required"`
	// Whether this message was sent by the authenticated user
	IsFromMe bool `json:"is_from_me" api:"required"`
	// DEPRECATED: Use `delivery_status == "read"` instead. Whether the message has
	// been read.
	//
	// Deprecated: deprecated
	IsRead bool `json:"is_read" api:"required"`
	// When the message was last updated
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// When the message was delivered
	DeliveredAt time.Time `json:"delivered_at" api:"nullable" format:"date-time"`
	// iMessage effect applied to a message (screen or bubble effect)
	Effect MessageEffect `json:"effect" api:"nullable"`
	// DEPRECATED: Use from_handle instead. Phone number of the message sender.
	//
	// Deprecated: deprecated
	From string `json:"from" api:"nullable"`
	// The sender of this message as a full handle object
	FromHandle shared.ChatHandle `json:"from_handle" api:"nullable"`
	// Message parts in order (text, media, and link)
	Parts []MessagePartUnion `json:"parts" api:"nullable"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	//
	// Deprecated: deprecated
	PreferredService shared.ServiceType `json:"preferred_service" api:"nullable"`
	// When the message was read
	ReadAt time.Time `json:"read_at" api:"nullable" format:"date-time"`
	// Present only when this message was recovered by reconciliation rather than
	// delivered live, and set to the time of that recovery. The field is omitted
	// entirely for normally-delivered messages, which is the overwhelming majority.
	// When present, expect `sent_at` to be substantially earlier — the message is
	// genuine but was ingested late, so it may not have appeared in earlier reads of
	// this conversation.
	ReconciledAt time.Time `json:"reconciled_at" format:"date-time"`
	// Indicates this message is a threaded reply to another message
	ReplyTo ReplyTo `json:"reply_to" api:"nullable"`
	// When the message was sent
	SentAt time.Time `json:"sent_at" api:"nullable" format:"date-time"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"nullable"`
	// Subject line of the message, shown in bold above the text. Null when the message
	// has none. Only iMessage and MMS support a subject. RCS does not: a subject sent
	// over RCS arrives merged into the text as its first line, and inbound RCS
	// messages never have one.
	Subject string `json:"subject" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		ChatID           respjson.Field
		CreatedAt        respjson.Field
		DeliveryStatus   respjson.Field
		IsDelivered      respjson.Field
		IsFromMe         respjson.Field
		IsRead           respjson.Field
		UpdatedAt        respjson.Field
		DeliveredAt      respjson.Field
		Effect           respjson.Field
		From             respjson.Field
		FromHandle       respjson.Field
		Parts            respjson.Field
		PreferredService respjson.Field
		ReadAt           respjson.Field
		ReconciledAt     respjson.Field
		ReplyTo          respjson.Field
		SentAt           respjson.Field
		Service          respjson.Field
		Subject          respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Message) RawJSON() string { return r.JSON.raw }
func (r *Message) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Current delivery status of a message
type MessageDeliveryStatus string

const (
	MessageDeliveryStatusPending   MessageDeliveryStatus = "pending"
	MessageDeliveryStatusQueued    MessageDeliveryStatus = "queued"
	MessageDeliveryStatusSent      MessageDeliveryStatus = "sent"
	MessageDeliveryStatusDelivered MessageDeliveryStatus = "delivered"
	MessageDeliveryStatusReceived  MessageDeliveryStatus = "received"
	MessageDeliveryStatusRead      MessageDeliveryStatus = "read"
	MessageDeliveryStatusFailed    MessageDeliveryStatus = "failed"
)

// MessagePartUnion contains all possible properties and values from
// [shared.TextPartResponse], [shared.MediaPartResponse],
// [shared.LinkPartResponse], [MessagePartIMessageAppPartResponse],
// [MessagePartAppClipPartResponse].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type MessagePartUnion struct {
	Reactions []shared.Reaction `json:"reactions"`
	Type      string            `json:"type"`
	Value     string            `json:"value"`
	// This field is from variant [shared.TextPartResponse].
	InlineStickers []shared.InlineStickerResponse `json:"inline_stickers"`
	// This field is from variant [shared.TextPartResponse].
	Mention string `json:"mention"`
	// This field is from variant [shared.TextPartResponse].
	MentionRange []int64 `json:"mention_range"`
	// This field is from variant [shared.TextPartResponse].
	Mentions []shared.TextPartResponseMention `json:"mentions"`
	// This field is from variant [shared.TextPartResponse].
	TextDecorations []shared.TextDecoration `json:"text_decorations"`
	// This field is from variant [shared.MediaPartResponse].
	ID string `json:"id"`
	// This field is from variant [shared.MediaPartResponse].
	Filename string `json:"filename"`
	// This field is from variant [shared.MediaPartResponse].
	MimeType string `json:"mime_type"`
	// This field is from variant [shared.MediaPartResponse].
	SizeBytes int64  `json:"size_bytes"`
	URL       string `json:"url"`
	// This field is from variant [MessagePartIMessageAppPartResponse].
	App MessagePartIMessageAppPartResponseApp `json:"app"`
	// This field is from variant [MessagePartIMessageAppPartResponse].
	Layout MessagePartIMessageAppPartResponseLayout `json:"layout"`
	// This field is from variant [MessagePartIMessageAppPartResponse].
	FallbackText string `json:"fallback_text"`
	// This field is from variant [MessagePartAppClipPartResponse].
	Description string `json:"description"`
	// This field is from variant [MessagePartAppClipPartResponse].
	ImageURL string `json:"image_url"`
	// This field is from variant [MessagePartAppClipPartResponse].
	Title string `json:"title"`
	JSON  struct {
		Reactions       respjson.Field
		Type            respjson.Field
		Value           respjson.Field
		InlineStickers  respjson.Field
		Mention         respjson.Field
		MentionRange    respjson.Field
		Mentions        respjson.Field
		TextDecorations respjson.Field
		ID              respjson.Field
		Filename        respjson.Field
		MimeType        respjson.Field
		SizeBytes       respjson.Field
		URL             respjson.Field
		App             respjson.Field
		Layout          respjson.Field
		FallbackText    respjson.Field
		Description     respjson.Field
		ImageURL        respjson.Field
		Title           respjson.Field
		raw             string
	} `json:"-"`
}

func (u MessagePartUnion) AsTextPartResponse() (v shared.TextPartResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagePartUnion) AsMediaPartResponse() (v shared.MediaPartResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagePartUnion) AsLinkPartResponse() (v shared.LinkPartResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagePartUnion) AsMessagePartIMessageAppPartResponse() (v MessagePartIMessageAppPartResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u MessagePartUnion) AsMessagePartAppClipPartResponse() (v MessagePartAppClipPartResponse) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u MessagePartUnion) RawJSON() string { return u.JSON.raw }

func (r *MessagePartUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An iMessage app card part.
type MessagePartIMessageAppPartResponse struct {
	// Identifies the iMessage app (Messages app extension) that backs the card.
	App MessagePartIMessageAppPartResponseApp `json:"app" api:"required"`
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
	Layout MessagePartIMessageAppPartResponseLayout `json:"layout" api:"required"`
	// Reactions on this message part
	Reactions []shared.Reaction `json:"reactions" api:"required"`
	// Indicates this is an iMessage app card part.
	//
	// Any of "imessage_app".
	Type string `json:"type" api:"required"`
	// The URL delivered to the iMessage app on tap.
	URL string `json:"url" api:"required" format:"uri"`
	// Fallback text for surfaces that cannot render the card.
	FallbackText string `json:"fallback_text" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		App          respjson.Field
		Layout       respjson.Field
		Reactions    respjson.Field
		Type         respjson.Field
		URL          respjson.Field
		FallbackText respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagePartIMessageAppPartResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagePartIMessageAppPartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the iMessage app (Messages app extension) that backs the card.
type MessagePartIMessageAppPartResponseApp struct {
	// Bundle identifier of the Messages app extension. Must not contain `:`.
	BundleID string `json:"bundle_id" api:"required"`
	// Display name of the app, shown by Messages' fallback UI.
	Name string `json:"name" api:"required"`
	// The app's 10-character uppercase alphanumeric team identifier.
	TeamID string `json:"team_id" api:"required"`
	// The owning app's App Store id (optional). When set, recipients without the
	// iMessage app installed see a "Get the app" affordance.
	AppStoreID int64 `json:"app_store_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BundleID    respjson.Field
		Name        respjson.Field
		TeamID      respjson.Field
		AppStoreID  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagePartIMessageAppPartResponseApp) RawJSON() string { return r.JSON.raw }
func (r *MessagePartIMessageAppPartResponseApp) UnmarshalJSON(data []byte) error {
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
type MessagePartIMessageAppPartResponseLayout struct {
	// Primary label, top-left and bold.
	Caption string `json:"caption"`
	// Text shown below `image_title`, overlaid on the card image. Requires
	// `image_url`.
	ImageSubtitle string `json:"image_subtitle"`
	// Bold text overlaid on the card image. Requires `image_url` (rejected without
	// it).
	ImageTitle string `json:"image_title"`
	// URL of an image (JPEG, PNG, HEIF, or WebP) to display as the card's preview
	// image; an unreachable or non-image URL returns a validation error. Renders for
	// all recipients regardless of whether they have the app. Note - requires a
	// trusted chat w/ inbound activity. In responses, this is the re-hosted
	// `cdn.linqapp.com` copy of the image you supplied, not your original URL.
	ImageURL string `json:"image_url" format:"uri"`
	// Secondary label, below `caption` on the left.
	Subcaption string `json:"subcaption"`
	// Label shown top-right.
	TrailingCaption string `json:"trailing_caption"`
	// Label shown below `trailing_caption`, on the right.
	TrailingSubcaption string `json:"trailing_subcaption"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Caption            respjson.Field
		ImageSubtitle      respjson.Field
		ImageTitle         respjson.Field
		ImageURL           respjson.Field
		Subcaption         respjson.Field
		TrailingCaption    respjson.Field
		TrailingSubcaption respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagePartIMessageAppPartResponseLayout) RawJSON() string { return r.JSON.raw }
func (r *MessagePartIMessageAppPartResponseLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An App Clip card part
type MessagePartAppClipPartResponse struct {
	// Reactions on this message part
	Reactions []shared.Reaction `json:"reactions" api:"required"`
	// Indicates this is an App Clip card part
	//
	// Any of "app_clip".
	Type string `json:"type" api:"required"`
	// The App Clip link the card opens
	Value string `json:"value" api:"required"`
	// The card's summary line, composed by Linq from the App Clip page
	Description string `json:"description"`
	// The card's preview image
	ImageURL string `json:"image_url"`
	// The card's headline, composed by Linq from the App Clip page
	Title string `json:"title"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reactions   respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		Description respjson.Field
		ImageURL    respjson.Field
		Title       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessagePartAppClipPartResponse) RawJSON() string { return r.JSON.raw }
func (r *MessagePartAppClipPartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// iMessage effect applied to a message (screen or bubble effect)
type MessageEffect struct {
	// Name of the effect. Common values:
	//
	//   - Screen effects: confetti, fireworks, lasers, sparkles, celebration, hearts,
	//     love, balloons, happy_birthday, echo, spotlight
	//   - Bubble effects: slam, loud, gentle, invisible
	Name string `json:"name"`
	// Type of effect
	//
	// Any of "screen", "bubble".
	Type MessageEffectType `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageEffect) RawJSON() string { return r.JSON.raw }
func (r *MessageEffect) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this MessageEffect to a MessageEffectParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// MessageEffectParam.Overrides()
func (r MessageEffect) ToParam() MessageEffectParam {
	return param.Override[MessageEffectParam](json.RawMessage(r.RawJSON()))
}

// Type of effect
type MessageEffectType string

const (
	MessageEffectTypeScreen MessageEffectType = "screen"
	MessageEffectTypeBubble MessageEffectType = "bubble"
)

// iMessage effect applied to a message (screen or bubble effect)
type MessageEffectParam struct {
	// Name of the effect. Common values:
	//
	//   - Screen effects: confetti, fireworks, lasers, sparkles, celebration, hearts,
	//     love, balloons, happy_birthday, echo, spotlight
	//   - Bubble effects: slam, loud, gentle, invisible
	Name param.Opt[string] `json:"name,omitzero"`
	// Type of effect
	//
	// Any of "screen", "bubble".
	Type MessageEffectType `json:"type,omitzero"`
	paramObj
}

func (r MessageEffectParam) MarshalJSON() (data []byte, err error) {
	type shadow MessageEffectParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageEffectParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this message is a threaded reply to another message
type ReplyTo struct {
	// The ID of the message to reply to
	MessageID string `json:"message_id" api:"required" format:"uuid"`
	// The specific message part to reply to (0-based index). Defaults to 0 (first
	// part) if not provided. Use this when replying to a specific part of a multipart
	// message.
	PartIndex int64 `json:"part_index"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MessageID   respjson.Field
		PartIndex   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReplyTo) RawJSON() string { return r.JSON.raw }
func (r *ReplyTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ReplyTo to a ReplyToParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ReplyToParam.Overrides()
func (r ReplyTo) ToParam() ReplyToParam {
	return param.Override[ReplyToParam](json.RawMessage(r.RawJSON()))
}

// Indicates this message is a threaded reply to another message
//
// The property MessageID is required.
type ReplyToParam struct {
	// The ID of the message to reply to
	MessageID string `json:"message_id" api:"required" format:"uuid"`
	// The specific message part to reply to (0-based index). Defaults to 0 (first
	// part) if not provided. Use this when replying to a specific part of a multipart
	// message.
	PartIndex param.Opt[int64] `json:"part_index,omitzero"`
	paramObj
}

func (r ReplyToParam) MarshalJSON() (data []byte, err error) {
	type shadow ReplyToParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReplyToParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Result of an auto-from send. Self-describing: which line was used, which chat
// the message landed in, whether a new chat was created, and the resulting message
// id(s).
type MessageNewResponse struct {
	// The resolved chat (reused or newly created) the message landed in.
	ChatID string `json:"chat_id" api:"required" format:"uuid"`
	// True when a new chat was created (new or failover), false on reuse.
	CreatedNewChat bool `json:"created_new_chat" api:"required"`
	// The line (E.164) the message was actually sent from.
	From string `json:"from" api:"required"`
	// Why this line/chat was chosen.
	FromSelection MessageNewResponseFromSelection `json:"from_selection" api:"required"`
	// Participants of the resolved chat.
	Handles []shared.ChatHandle `json:"handles" api:"required"`
	// Whether the resolved chat is a group chat.
	IsGroup bool `json:"is_group" api:"required"`
	// A message that was sent (used in CreateChat and SendMessage responses)
	Message SentMessage `json:"message" api:"required"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service shared.ServiceType `json:"service" api:"required"`
	// Set ONLY on `failover_flagged`: the abandoned flagged chat that was NOT sent
	// into. Null otherwise.
	PreviousChatID string `json:"previous_chat_id" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChatID         respjson.Field
		CreatedNewChat respjson.Field
		From           respjson.Field
		FromSelection  respjson.Field
		Handles        respjson.Field
		IsGroup        respjson.Field
		Message        respjson.Field
		Service        respjson.Field
		PreviousChatID respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageNewResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why this line/chat was chosen.
type MessageNewResponseFromSelection struct {
	//   - `reused_active_chat` — reused an existing chat on its healthy line
	//   - `new_best_number` — created a new chat on the best available line
	//   - `failover_flagged` — no existing chat for these recipients was on a line that
	//     could send; created a new chat on a fresh line
	//
	// Any of "reused_active_chat", "new_best_number", "failover_flagged".
	Reason string `json:"reason" api:"required"`
	// True only when an existing chat was reused.
	ReusedExistingChat bool `json:"reused_existing_chat" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reason             respjson.Field
		ReusedExistingChat respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageNewResponseFromSelection) RawJSON() string { return r.JSON.raw }
func (r *MessageNewResponseFromSelection) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageAddReactionResponse struct {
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
func (r MessageAddReactionResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageAddReactionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response for sending a message to a chat
type MessageUpdateAppCardResponse struct {
	// Unique identifier of the chat this message was sent to
	ChatID string `json:"chat_id" api:"required" format:"uuid"`
	// A message that was sent (used in CreateChat and SendMessage responses)
	Message SentMessage `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ChatID      respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageUpdateAppCardResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageUpdateAppCardResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageUpdateStickerPlacementResponse struct {
	Status  string `json:"status"`
	Success bool   `json:"success"`
	TraceID string `json:"trace_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Status      respjson.Field
		Success     respjson.Field
		TraceID     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageUpdateStickerPlacementResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageUpdateStickerPlacementResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageNewParams struct {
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
	// Recipient handles (E.164 phone numbers or email addresses). One handle is a
	// direct chat; multiple handles a group chat. Order-independent — the set
	// identifies the chat.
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
	// Text-only fallback that **replaces** `message` ONLY on the failover branch —
	// when a chat with these recipients already existed but its line was flagged, so a
	// new chat is created on a fresh line. On that branch this text is sent as the
	// single message instead of `message` (the recipient is on a new number, so you
	// typically want a fresh-number-appropriate opener rather than the original
	// content). Ignored otherwise (a healthy reuse, or genuine first contact). Carries
	// no parts, media, or effects — exactly one message is ever sent.
	ContinuationMessage MessageNewParamsContinuationMessage `json:"continuation_message,omitzero"`
	// Lines (E.164) not to pick for this send. Applies for this request only — nothing
	// is remembered between calls.
	//
	// **Exclusion only affects picking a line for a new chat.** If `to` already has a
	// chat, that chat is reused on its own line, and a chat on a non-excluded line is
	// preferred when there is more than one. If the only chat these recipients have is
	// on an excluded line, it is still reused — an exclusion never abandons a live
	// chat or moves it to a new number. Check `from` in the response to see the line
	// that was actually used.
	//
	// Numbers that are not your lines are ignored. Every entry must be E.164 — a value
	// like `4155551234` is rejected rather than silently skipped. Excluding every one
	// of your available lines returns 400 when a line has to be picked.
	ExcludeFrom []string `json:"exclude_from,omitzero"`
	// The kind of line: `iMessage` for an iMessage-capable line, `RCS` for an RCS-only
	// line, which sends RCS and SMS but never iMessage. Same values as the `type`
	// parameter on `GET /v3/available_number`. A property of the line itself, so
	// unlike `service` it does not change with the conversation: an iMessage-capable
	// line can still carry an RCS or SMS conversation.
	//
	// Any of "iMessage", "RCS".
	LineType MessageNewParamsLineType `json:"line_type,omitzero"`
	paramObj
}

func (r MessageNewParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Text-only fallback that **replaces** `message` ONLY on the failover branch —
// when a chat with these recipients already existed but its line was flagged, so a
// new chat is created on a fresh line. On that branch this text is sent as the
// single message instead of `message` (the recipient is on a new number, so you
// typically want a fresh-number-appropriate opener rather than the original
// content). Ignored otherwise (a healthy reuse, or genuine first contact). Carries
// no parts, media, or effects — exactly one message is ever sent.
//
// The property Text is required.
type MessageNewParamsContinuationMessage struct {
	// The replacement message text, sent as the single message on failover.
	Text string `json:"text" api:"required"`
	paramObj
}

func (r MessageNewParamsContinuationMessage) MarshalJSON() (data []byte, err error) {
	type shadow MessageNewParamsContinuationMessage
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageNewParamsContinuationMessage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The kind of line: `iMessage` for an iMessage-capable line, `RCS` for an RCS-only
// line, which sends RCS and SMS but never iMessage. Same values as the `type`
// parameter on `GET /v3/available_number`. A property of the line itself, so
// unlike `service` it does not change with the conversation: an iMessage-capable
// line can still carry an RCS or SMS conversation.
type MessageNewParamsLineType string

const (
	MessageNewParamsLineTypeIMessage MessageNewParamsLineType = "iMessage"
	MessageNewParamsLineTypeRCS      MessageNewParamsLineType = "RCS"
)

type MessageUpdateParams struct {
	// New text content for the message part
	Text string `json:"text" api:"required"`
	// Index of the message part to edit. Defaults to 0.
	PartIndex param.Opt[int64] `json:"part_index,omitzero"`
	paramObj
}

func (r MessageUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageAddReactionParams struct {
	// Whether to add or remove the reaction
	//
	// Any of "add", "remove".
	Operation MessageAddReactionParamsOperation `json:"operation,omitzero" api:"required"`
	// Type of reaction. Standard iMessage tapbacks are love, like, dislike, laugh,
	// emphasize, question. Custom tapbacks have type "custom": an emoji tapback
	// carries the emoji in the custom_emoji field, and an image tapback carries the
	// image in the sticker field. Sticker reactions have type "sticker" with sticker
	// attachment details in the sticker field.
	//
	// Any of "love", "like", "dislike", "laugh", "emphasize", "question", "custom",
	// "sticker".
	Type shared.ReactionType `json:"type,omitzero" api:"required"`
	// Reference to an image pre-uploaded via `POST /v3/attachments`. Valid when type
	// is "sticker", or when adding a type "custom" reaction to make it an image
	// tapback.
	//
	// Exactly one of `emoji`, `url` or `attachment_id` is required when type is
	// "sticker".
	AttachmentID param.Opt[string] `json:"attachment_id,omitzero" format:"uuid"`
	// Custom emoji string. When adding a type "custom" reaction, provide exactly one
	// of `custom_emoji`, `url` or `attachment_id`. To remove an emoji reaction, pass
	// the same `custom_emoji`.
	//
	// This is a **tapback** — the emoji sits in the tapback bubble on the corner of
	// the message. To peel an emoji onto the message as a draggable sticker instead,
	// use type "sticker" with `emoji`.
	CustomEmoji param.Opt[string] `json:"custom_emoji,omitzero"`
	// A single emoji to peel onto the message as a sticker. Only valid when type is
	// "sticker".
	//
	// Exactly one of `emoji`, `url` or `attachment_id` is required when type is
	// "sticker".
	//
	// Not to be confused with `custom_emoji`, which produces a tapback.
	Emoji param.Opt[string] `json:"emoji,omitzero"`
	// Optional index of the message part to react to. If not provided, reacts to the
	// entire message (part 0).
	PartIndex param.Opt[int64] `json:"part_index,omitzero"`
	// Linq attachment URL of the image — the `download_url` returned by
	// `POST /v3/attachments`. Valid when type is "sticker", or when adding a type
	// "custom" reaction to make it an image tapback.
	//
	// The image must already be stored with us. To use an image from elsewhere, upload
	// it with `POST /v3/attachments` first and pass `attachment_id`.
	//
	// Exactly one of `emoji`, `url` or `attachment_id` is required when type is
	// "sticker".
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	// Optional position, size and rotation of a sticker on the target bubble. Only
	// valid when type is "sticker".
	//
	// `x` and `y` set where the sticker's centre lands, as a fraction of the target
	// bubble's width and height:
	//
	// | Position            | `x` | `y` |
	// | ------------------- | --- | --- |
	// | Top-left corner     | 0   | 0   |
	// | Top-right corner    | 1   | 0   |
	// | Centre              | 0.5 | 0.5 |
	// | Bottom-left corner  | 0   | 1   |
	// | Bottom-right corner | 1   | 1   |
	//
	// Every field is independent and optional. Omit `x` and `y` and the sticker lands
	// on the top-left corner.
	//
	// Position and size are relative to the target bubble, so a sticker keeps its
	// place on the bubble on every device. Its size follows the bubble's width: the
	// same sticker is drawn smaller on a bubble that a recipient's screen renders
	// narrower than the sender's.
	Placement MessageAddReactionParamsPlacement `json:"placement,omitzero"`
	paramObj
}

func (r MessageAddReactionParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageAddReactionParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageAddReactionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether to add or remove the reaction
type MessageAddReactionParamsOperation string

const (
	MessageAddReactionParamsOperationAdd    MessageAddReactionParamsOperation = "add"
	MessageAddReactionParamsOperationRemove MessageAddReactionParamsOperation = "remove"
)

// Optional position, size and rotation of a sticker on the target bubble. Only
// valid when type is "sticker".
//
// `x` and `y` set where the sticker's centre lands, as a fraction of the target
// bubble's width and height:
//
// | Position            | `x` | `y` |
// | ------------------- | --- | --- |
// | Top-left corner     | 0   | 0   |
// | Top-right corner    | 1   | 0   |
// | Centre              | 0.5 | 0.5 |
// | Bottom-left corner  | 0   | 1   |
// | Bottom-right corner | 1   | 1   |
//
// Every field is independent and optional. Omit `x` and `y` and the sticker lands
// on the top-left corner.
//
// Position and size are relative to the target bubble, so a sticker keeps its
// place on the bubble on every device. Its size follows the bubble's width: the
// same sticker is drawn smaller on a bubble that a recipient's screen renders
// narrower than the sender's.
type MessageAddReactionParamsPlacement struct {
	// Clockwise rotation in degrees.
	Rotation param.Opt[float64] `json:"rotation,omitzero"`
	// How large the sticker is drawn. Omit it for the default size — equivalent to `1`
	// for an image, or `0.5` for an emoji.
	//
	// Values outside 0.05–2.5 are clamped rather than rejected.
	//
	// Scale is linear, so 2.5 is a little over six times the area.
	Scale param.Opt[float64] `json:"scale,omitzero"`
	// Where the sticker's centre sits horizontally, as a fraction of the target
	// bubble's width: 0 is its left edge, 0.5 its centre and 1 its right edge. Values
	// outside -1–1 are clamped.
	//
	// Avoid negative values: a sticker left of a received bubble makes the recipient's
	// device shift the whole message to fit it.
	X param.Opt[float64] `json:"x,omitzero"`
	// Where the sticker's centre sits vertically, as a fraction of the target bubble's
	// height: 0 is its top edge, 0.5 its centre and 1 its bottom edge. Negative values
	// place it above the bubble; `-0.3` sits just above the top edge. Values outside
	// -1–1 are clamped.
	Y param.Opt[float64] `json:"y,omitzero"`
	// Which point of the sticker sits at `x`/`y`. Omit it to place the sticker's
	// centre there, as without `anchor`.
	//
	// Use it to line a sticker up with the bubble's edges:
	// `x: 1, y: 0, anchor: "bottom_right"` rests the sticker on the bubble's top-right
	// corner, right edges flush. With `anchor` set, `x`/`y` past the bubble's edge are
	// measured in sticker widths/heights, so `y: -0.1` lifts it clear by the same gap
	// on every message. A sticker never extends past the bubble's left edge.
	//
	// With `anchor` set, `scale` is the size on an iPhone on every message, and the
	// edges stay lined up on every device. Other screens scale the sticker with the
	// bubble.
	//
	// Any of "top_left", "top", "top_right", "left", "center", "right", "bottom_left",
	// "bottom", "bottom_right".
	Anchor string `json:"anchor,omitzero"`
	paramObj
}

func (r MessageAddReactionParamsPlacement) MarshalJSON() (data []byte, err error) {
	type shadow MessageAddReactionParamsPlacement
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageAddReactionParamsPlacement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[MessageAddReactionParamsPlacement](
		"anchor", "top_left", "top", "top_right", "left", "center", "right", "bottom_left", "bottom", "bottom_right",
	)
}

type MessageListMessagesThreadParams struct {
	// Pagination cursor from previous next_cursor response
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of messages to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Sort order for messages (asc = oldest first, desc = newest first)
	//
	// Any of "asc", "desc".
	Order MessageListMessagesThreadParamsOrder `query:"order,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessageListMessagesThreadParams]'s query parameters as
// `url.Values`.
func (r MessageListMessagesThreadParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order for messages (asc = oldest first, desc = newest first)
type MessageListMessagesThreadParamsOrder string

const (
	MessageListMessagesThreadParamsOrderAsc  MessageListMessagesThreadParamsOrder = "asc"
	MessageListMessagesThreadParamsOrderDesc MessageListMessagesThreadParamsOrder = "desc"
)

type MessageUpdateAppCardParams struct {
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
	Layout MessageUpdateAppCardParamsLayout `json:"layout,omitzero" api:"required"`
	// Text shown on surfaces that cannot render the card (notifications, lock screen).
	// Defaults to the caption when omitted.
	FallbackText param.Opt[string] `json:"fallback_text,omitzero"`
	// Whether the updated card renders as your app's interactive balloon for
	// recipients who have your iMessage app installed. `true` (default) lets your
	// installed extension draw its live view; `false` always shows the static `layout`
	// card. Recipients without your app always see the static card regardless of this
	// flag.
	//
	// Defaults to `true` when omitted — it is **not** inherited from the original
	// card. To keep a card static across updates, re-send `interactive: false` on each
	// update.
	Interactive param.Opt[bool] `json:"interactive,omitzero"`
	// URL the recipient's app opens when they tap the updated card.
	//
	// Mutually exclusive with `experience` and `raw_payload_data`.
	URL param.Opt[string] `json:"url,omitzero" format:"uri"`
	// Identifies the iMessage app (Messages app extension) that backs the card.
	App MessageUpdateAppCardParamsApp `json:"app,omitzero"`
	// Invokes an action on an experience — a third party that renders inside Linq's
	// iMessage app. Linq resolves the recipient's connection, mints any session the
	// action needs, composes the card and sends it; none of that is visible to you.
	//
	// Call `GET /v3/experiences/{experience}` for the actions you may invoke and the
	// fields each accepts.
	Experience MessageUpdateAppCardParamsExperience `json:"experience,omitzero"`
	paramObj
}

func (r MessageUpdateAppCardParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateAppCardParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateAppCardParams) UnmarshalJSON(data []byte) error {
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
type MessageUpdateAppCardParamsLayout struct {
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

func (r MessageUpdateAppCardParamsLayout) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateAppCardParamsLayout
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateAppCardParamsLayout) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the iMessage app (Messages app extension) that backs the card.
//
// The properties BundleID, Name, TeamID are required.
type MessageUpdateAppCardParamsApp struct {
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

func (r MessageUpdateAppCardParamsApp) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateAppCardParamsApp
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateAppCardParamsApp) UnmarshalJSON(data []byte) error {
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
type MessageUpdateAppCardParamsExperience struct {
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

func (r MessageUpdateAppCardParamsExperience) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateAppCardParamsExperience
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateAppCardParamsExperience) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageUpdateStickerPlacementParams struct {
	MessageID string `path:"messageId" api:"required" format:"uuid" json:"-"`
	// Optional position, size and rotation of a sticker on the target bubble. Only
	// valid when type is "sticker".
	//
	// `x` and `y` set where the sticker's centre lands, as a fraction of the target
	// bubble's width and height:
	//
	// | Position            | `x` | `y` |
	// | ------------------- | --- | --- |
	// | Top-left corner     | 0   | 0   |
	// | Top-right corner    | 1   | 0   |
	// | Centre              | 0.5 | 0.5 |
	// | Bottom-left corner  | 0   | 1   |
	// | Bottom-right corner | 1   | 1   |
	//
	// Every field is independent and optional. Omit `x` and `y` and the sticker lands
	// on the top-left corner.
	//
	// Position and size are relative to the target bubble, so a sticker keeps its
	// place on the bubble on every device. Its size follows the bubble's width: the
	// same sticker is drawn smaller on a bubble that a recipient's screen renders
	// narrower than the sender's.
	Placement MessageUpdateStickerPlacementParamsPlacement `json:"placement,omitzero" api:"required"`
	paramObj
}

func (r MessageUpdateStickerPlacementParams) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateStickerPlacementParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateStickerPlacementParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Optional position, size and rotation of a sticker on the target bubble. Only
// valid when type is "sticker".
//
// `x` and `y` set where the sticker's centre lands, as a fraction of the target
// bubble's width and height:
//
// | Position            | `x` | `y` |
// | ------------------- | --- | --- |
// | Top-left corner     | 0   | 0   |
// | Top-right corner    | 1   | 0   |
// | Centre              | 0.5 | 0.5 |
// | Bottom-left corner  | 0   | 1   |
// | Bottom-right corner | 1   | 1   |
//
// Every field is independent and optional. Omit `x` and `y` and the sticker lands
// on the top-left corner.
//
// Position and size are relative to the target bubble, so a sticker keeps its
// place on the bubble on every device. Its size follows the bubble's width: the
// same sticker is drawn smaller on a bubble that a recipient's screen renders
// narrower than the sender's.
type MessageUpdateStickerPlacementParamsPlacement struct {
	// Clockwise rotation in degrees.
	Rotation param.Opt[float64] `json:"rotation,omitzero"`
	// How large the sticker is drawn. Omit it for the default size — equivalent to `1`
	// for an image, or `0.5` for an emoji.
	//
	// Values outside 0.05–2.5 are clamped rather than rejected.
	//
	// Scale is linear, so 2.5 is a little over six times the area.
	Scale param.Opt[float64] `json:"scale,omitzero"`
	// Where the sticker's centre sits horizontally, as a fraction of the target
	// bubble's width: 0 is its left edge, 0.5 its centre and 1 its right edge. Values
	// outside -1–1 are clamped.
	//
	// Avoid negative values: a sticker left of a received bubble makes the recipient's
	// device shift the whole message to fit it.
	X param.Opt[float64] `json:"x,omitzero"`
	// Where the sticker's centre sits vertically, as a fraction of the target bubble's
	// height: 0 is its top edge, 0.5 its centre and 1 its bottom edge. Negative values
	// place it above the bubble; `-0.3` sits just above the top edge. Values outside
	// -1–1 are clamped.
	Y param.Opt[float64] `json:"y,omitzero"`
	// Which point of the sticker sits at `x`/`y`. Omit it to place the sticker's
	// centre there, as without `anchor`.
	//
	// Use it to line a sticker up with the bubble's edges:
	// `x: 1, y: 0, anchor: "bottom_right"` rests the sticker on the bubble's top-right
	// corner, right edges flush. With `anchor` set, `x`/`y` past the bubble's edge are
	// measured in sticker widths/heights, so `y: -0.1` lifts it clear by the same gap
	// on every message. A sticker never extends past the bubble's left edge.
	//
	// With `anchor` set, `scale` is the size on an iPhone on every message, and the
	// edges stay lined up on every device. Other screens scale the sticker with the
	// bubble.
	//
	// Any of "top_left", "top", "top_right", "left", "center", "right", "bottom_left",
	// "bottom", "bottom_right".
	Anchor string `json:"anchor,omitzero"`
	paramObj
}

func (r MessageUpdateStickerPlacementParamsPlacement) MarshalJSON() (data []byte, err error) {
	type shadow MessageUpdateStickerPlacementParamsPlacement
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MessageUpdateStickerPlacementParamsPlacement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[MessageUpdateStickerPlacementParamsPlacement](
		"anchor", "top_left", "top", "top_right", "left", "center", "right", "bottom_left", "bottom", "bottom_right",
	)
}
