// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package linqgo

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/linq-team/linq-go/internal/requestconfig"
	"github.com/linq-team/linq-go/option"
)

// Client creates a struct with services and top level methods that help with
// interacting with the linq-api-v3 API. You should not instantiate this client
// directly, and instead use the [NewClient] method instead.
type Client struct {
	Options []option.RequestOption
	Chats   ChatService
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
	Messages MessageService
	// Send files (images, videos, documents, audio) with messages by providing a URL
	// in a media part. Pre-uploading via `POST /v3/attachments` is **optional** and
	// only needed for specific optimization scenarios.
	//
	// ## Sending Media via URL (up to 10MB)
	//
	// Provide a publicly accessible HTTPS URL with a
	// [supported media type](#supported-file-types) in the `url` field of a media
	// part.
	//
	// ```json
	//
	//	{
	//	  "parts": [{ "type": "media", "url": "https://your-cdn.com/images/photo.jpg" }]
	//	}
	//
	// ```
	//
	// This works with any URL you already host — no pre-upload step required.
	// **Maximum file size: 10MB.**
	//
	// ## Pre-Upload (required for files over 10MB)
	//
	// Use `POST /v3/attachments` when you want to:
	//
	//   - **Send files larger than 10MB** (up to 100MB) — URL-based downloads are
	//     limited to 10MB
	//   - **Send the same file to many recipients** — upload once, reuse the
	//     `attachment_id` without re-downloading each time
	//   - **Reduce message send latency** — the file is already stored, so sending is
	//     faster
	//
	// **How it works:**
	//
	//  1. `POST /v3/attachments` with file metadata → returns a presigned `upload_url`
	//     (valid for **15 minutes**) and a reusable `attachment_id`
	//  2. PUT the raw file bytes to the `upload_url` with the `required_headers` (no
	//     JSON or multipart — just the binary content)
	//  3. Reference the `attachment_id` in your media part when sending messages (stays
	//     valid unless deleted — see [Attachment Lifetime](#attachment-lifetime))
	//
	// **Key difference:** When you provide an external `url`, we download and process
	// the file on every send. When you use a pre-uploaded `attachment_id`, the file is
	// already stored — so repeated sends skip the download step entirely.
	//
	// ## Attachment Lifetime
	//
	// An `attachment_id` and its CDN URL stay valid until the file is deleted. Three
	// things delete it:
	//
	// | Trigger                                                  | Applies to                                                                                                                                                                                             |
	// | -------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
	// | `DELETE /v3/attachments/{attachmentId}`                  | Any attachment you own                                                                                                                                                                                 |
	// | Ephemeral **attachments** tier (24–48h storage backstop) | Attachments on ephemeral-tier partners or phone numbers                                                                                                                                                |
	// | Ephemeral **messages** tier                              | Does **not** remove attachment bytes on its own: ephemeral-tier objects are removed by the 24–48h storage backstop above, and persistent-tier attachments are kept until you `DELETE` them explicitly. |
	//
	// Deletion is not reversible, and there is no `attachment.deleted` webhook. On
	// either ephemeral tier, download anything you need to keep when you receive it
	// rather than re-fetching later, and do not assume a pre-uploaded `attachment_id`
	// can be reused indefinitely.
	//
	// ## Domain Allowlisting
	//
	// Attachment URLs in API responses are served from `cdn.linqapp.com`. This
	// includes:
	//
	// - `url` fields in media and voice memo message parts
	// - `download_url` fields in attachment and upload response objects
	//
	// If your application enforces domain allowlists (e.g., for SSRF protection), add:
	//
	// ```
	// cdn.linqapp.com
	// ```
	//
	// ## Supported File Types
	//
	// - **Images:** JPEG, PNG, GIF, HEIC, HEIF, TIFF, BMP
	// - **Videos:** MP4, MOV, M4V
	// - **Audio:** M4A, AAC, MP3, WAV, AIFF, CAF, AMR
	// - **Documents:** PDF, TXT, RTF, CSV, Office formats, ZIP
	// - **Contact & Calendar:** VCF, ICS
	//
	// Files you send are delivered as-is. The exception is voice memos: MP3 and M4A
	// are converted to CAF so they play as voice messages.
	//
	// ## Receiving Attachments
	//
	// If a file can't be retrieved, the received message omits that media part and
	// keeps the text and any other available files. If no parts remain, the
	// `message.received` webhook sends `parts: []`. The parts that remain keep their
	// original part index, so a reaction or reply can point to an index that is higher
	// than their position in `parts`.
	//
	// ## Receiving Images and Audio
	//
	// On iMessage lines, inbound HEIC, HEIF, TIFF and CAF media is converted before it
	// reaches you, so you don't need to transcode it yourself:
	//
	// | Contact sent     | You receive                                                      |
	// | ---------------- | ---------------------------------------------------------------- |
	// | HEIC, HEIF, TIFF | JPEG: `mime_type` is `image/jpeg` and `filename` ends in `.jpeg` |
	// | CAF (voice memo) | M4A: `mime_type` is `audio/mp4` and `filename` ends in `.m4a`    |
	//
	// `size_bytes` is the size of the converted file. Everything else arrives
	// unchanged.
	//
	// ## Audio: Attachment vs Voice Memo
	//
	// Audio files sent as media parts appear as **downloadable file attachments** in
	// iMessage. To send audio as an **iMessage voice memo bubble** (with native inline
	// playback UI), use the dedicated `POST /v3/chats/{chatId}/voicememo` endpoint
	// instead.
	//
	// ## File Size Limits
	//
	// - **URL-based (`url` field):** 10MB maximum
	// - **Pre-upload (`attachment_id`):** 100MB maximum
	//
	// ## Security & Ownership
	//
	// Every attachment is bound to the partner account that created or received it.
	// The API enforces ownership on every operation that touches an attachment —
	// sending, retrieving, deleting.
	//
	// **What this means for you:**
	//
	//   - An attachment created under your API key can only be referenced by your API
	//     key.
	//   - Submitting another partner's `attachment_id` returns `404 Not Found`. We do
	//     not disclose whether the id exists or belongs to someone else.
	//   - Submitting a CDN URL that resolves to another partner's attachment is rejected
	//     before the send is attempted.
	//   - Ownership enforcement applies uniformly across send, create-chat, voice memo,
	//     retrieve, and delete operations.
	//
	// Every attachment-affecting endpoint requires a valid partner API key.
	// Unauthenticated calls return `401 Unauthorized`.
	//
	// ## Attachment URL Patterns
	//
	// Attachment URLs in API responses and webhook payloads use one of two layouts,
	// depending on the attachment's tier:
	//
	// | Tier                 | URL pattern                                                                            | TTL                                                                                              |
	// | -------------------- | -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
	// | Persistent (default) | `https://cdn.linqapp.com/attachments/partners/{partner_id}/{attachment_id}/{filename}` | Long-lived — the URL itself does not expire, but see [Attachment Lifetime](#attachment-lifetime) |
	// | Ephemeral            | Pre-signed URL pointing at the ephemeral prefix on `cdn.linqapp.com`                   | 15 minutes per signed URL — re-fetch via the API for a fresh URL                                 |
	//
	// Inbound media you receive over webhooks uses the same layout your outbound sends
	// produce, so the URL you store and the URL you build look identical — no special
	// casing in your client.
	//
	// ## Ephemeral Attachments (Privacy Tier)
	//
	// For regulated or sensitive content, opt in to the **ephemeral attachments** tier
	// by contacting your Linq support contact. You can request it at two scopes:
	//
	// | Scope                | Effect                                                                                                                     |
	// | -------------------- | -------------------------------------------------------------------------------------------------------------------------- |
	// | **Partner-wide**     | Every outbound and inbound attachment on every phone number under your account is routed through the ephemeral tier.       |
	// | **Per phone number** | Only the specified phone numbers route their attachments through the ephemeral tier. The rest stay on the persistent tier. |
	//
	// **Behavioral differences vs the persistent default:**
	//
	// | Aspect                  | Persistent              | Ephemeral                                                                                                                                     |
	// | ----------------------- | ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
	// | Download URL form       | Long-lived CDN URL      | Pre-signed URL with short TTL                                                                                                                 |
	// | Retention floor         | Until you call `DELETE` | **Hard backstop: 24–48h** — even without an explicit `DELETE`, the platform removes the underlying bytes within roughly 24–48 hours of upload |
	// | URL re-fetch            | Not required            | Fetch via `GET /v3/attachments/{attachmentId}` for a fresh signed URL after TTL expiry                                                        |
	// | Cross-partner isolation | Enforced                | Enforced                                                                                                                                      |
	//
	// **When to choose ephemeral:**
	//
	//   - Your downstream system processes the file immediately on receipt and does not
	//     need to re-read it later.
	//   - You have a compliance requirement that the platform must not retain
	//     attachments beyond a short window.
	//   - The content is high-sensitivity (PHI, financial documents, identity
	//     verification) and you do not want it sitting behind a long-lived URL.
	//
	// **Important:** ephemeral applies in _both directions_ — outbound files you
	// upload **and** inbound media received by the phone numbers in that scope.
	// Download bytes you need to keep promptly, or fetch a fresh signed URL via the
	// API when needed.
	//
	// ## Deleting an Attachment
	//
	// To permanently remove an attachment you own, use:
	//
	// ```http
	// DELETE /v3/attachments/{attachmentId}
	// Authorization: Bearer <your_api_key>
	// ```
	//
	// **What this does:**
	//
	// 1. Verifies the attachment is owned by your account. Returns `404` otherwise.
	// 2. Removes the underlying file from Linq storage.
	// 3. Records an audit entry (timestamp, partner, attachment id).
	//
	// **Response codes:**
	//
	// | Status                      | Meaning                                                                                                                                         |
	// | --------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
	// | `204 No Content`            | Deletion succeeded. The attachment is removed from Linq storage; a persistent attachment's CDN URL can serve cached copies briefly (see below). |
	// | `400 Bad Request`           | `attachmentId` is not a valid UUID.                                                                                                             |
	// | `401 Unauthorized`          | Missing or invalid API key.                                                                                                                     |
	// | `404 Not Found`             | Attachment does not exist or is not owned by your account.                                                                                      |
	// | `500 Internal Server Error` | Transient infrastructure issue — safe to retry.                                                                                                 |
	//
	// **Effect on message history:**
	//
	//   - Messages that referenced the deleted attachment remain visible.
	//   - The message part that pointed at the attachment is preserved with no
	//     attachment reference.
	//   - Webhook payloads previously delivered to you retain the original URL string.
	//     Once the URL stops serving the file, requests to it return an error (`403` or
	//     `404`).
	//
	// **When the URL stops working:** the file is deleted from Linq storage before
	// `204` is returned. Ephemeral and zero-retention URLs stop working immediately. A
	// persistent attachment's URL is served through a CDN, and copies cached at its
	// edge locations are cleared after the `204`. Until then, the old URL can still
	// download the file, usually for under a minute and in rare cases for a few
	// minutes. If you need to confirm deletion, poll the URL until it returns an
	// error.
	//
	// Deletion is **irreversible**. Once `204` is returned, the file is removed from
	// Linq storage — there is no undelete.
	//
	// ## Inbound Media Flow
	//
	// When one of your phone numbers receives a message with media (image, video,
	// audio, document), the platform:
	//
	//  1. Stores the file under your partner account.
	//  2. Records metadata linked to the inbound message.
	//  3. Delivers a webhook whose `parts[]` array includes a `media` part with a `url`
	//     pointing at `cdn.linqapp.com`.
	//  4. If the receiving phone is opted in to ephemeral, the `url` is a short-TTL
	//     signed URL.
	//
	// You can acknowledge the webhook without fetching the file inline, and lazy-load
	// via `GET /v3/attachments/{attachmentId}` later. For ephemeral attachments,
	// retrieving via the API always returns a freshly-signed URL.
	//
	// ## Data Lifecycle Summary
	//
	// | Data                                                | Persistent tier                        | Ephemeral tier                                                                                                                                                                                                                                                                                                              |
	// | --------------------------------------------------- | -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
	// | Attachment bytes                                    | Retained until you `DELETE`            | **Auto-removed within roughly 24–48 hours** of upload, independently of any message window. Also removable via `DELETE`                                                                                                                                                                                                     |
	// | Attachment metadata (id, filename, mime type, size) | Retained until you `DELETE`            | Removed alongside the bytes                                                                                                                                                                                                                                                                                                 |
	// | Message body & parts                                | Retained per message-retention policy  | Retained per message-retention policy — unless the line also has **ephemeral messages** enabled (see the Messages page), in which case the message's text, formatting, and attachment references are no longer retrievable through the API 24 hours after creation. Metadata is retained; see the Messages page for details |
	// | Audit log of deletions                              | Retained per platform retention policy | Retained per platform retention policy                                                                                                                                                                                                                                                                                      |
	//
	// **In transit:** TLS 1.2+ everywhere. **At rest:** AES-256 (server-side
	// encryption).
	//
	// ## Compliance Checklist
	//
	// If you're integrating Linq under a security or privacy review, here is the short
	// list:
	//
	//   - Allowlist exactly one outbound domain: `cdn.linqapp.com`.
	//   - Decide whether you need ephemeral attachments (high-sensitivity content) —
	//     request enablement through your Linq support contact.
	//   - Implement `DELETE /v3/attachments/{attachmentId}` calls in your deletion
	//     workflow.
	//   - Persist any attachments your application needs long-term — Linq is the
	//     authoritative source until you delete, but the ephemeral tier auto-purges
	//     within roughly 24–48 hours of upload.
	//   - For audit: every deletion is logged on Linq's side. Surface a confirmation in
	//     your application UI based on the `204` response.
	//   - For end-user "right to delete" requests: enumerate attachment ids and `DELETE`
	//     each. The platform does not provide a partner-wide wipe endpoint — deletion is
	//     per-attachment by design.
	Attachments AttachmentService
	// Phone Numbers represent the phone numbers assigned to your partner account.
	//
	// Use the list phone numbers endpoint to discover which phone numbers are
	// available for sending messages.
	//
	// When creating chats, listing chats, or sending a voice memo, use one of your
	// assigned phone numbers in the `from` field.
	//
	// **Ineligible numbers.** A number can temporarily lose the ability to deliver
	// messages. While it is in that state, requests that would produce new activity on
	// it — sending a message, creating a chat, reacting, typing, group actions — are
	// rejected with `403` (error code `2027`) before anything is created. Reads keep
	// working, so your existing chats, messages, and history stay available. Omit
	// `from` on `POST /v3/messages` and we pick an eligible number for you, skipping
	// ineligible ones; if none of your assigned numbers are eligible, you get `409`
	// (no `from` number was ever chosen, so there's no specific number to blame with a
	// `403`).
	//
	// **Published vs unpublished.** A _published_ number is available for your account
	// to use. Only published numbers appear in `GET /v3/phone_numbers`.
	//
	// Unpublished numbers allow `GET` requests. `POST`, `PUT`, `PATCH`, and `DELETE`
	// requests that change a chat return `403` with error code `2033`
	// (`Phone number is unpublished`).
	//
	// A number's existing data is preserved when its status changes to unpublished.
	// Unpublished status alone does not block reads, blocked-handle management, or
	// deletion of your data. Existing authorization, retention, and endpoint rules
	// still apply.
	//
	// Webhook events are suppressed for affected numbers when their publication status
	// is known to be unpublished.
	Phonenumbers PhonenumberService
	// Phone Numbers represent the phone numbers assigned to your partner account.
	//
	// Use the list phone numbers endpoint to discover which phone numbers are
	// available for sending messages.
	//
	// When creating chats, listing chats, or sending a voice memo, use one of your
	// assigned phone numbers in the `from` field.
	//
	// **Ineligible numbers.** A number can temporarily lose the ability to deliver
	// messages. While it is in that state, requests that would produce new activity on
	// it — sending a message, creating a chat, reacting, typing, group actions — are
	// rejected with `403` (error code `2027`) before anything is created. Reads keep
	// working, so your existing chats, messages, and history stay available. Omit
	// `from` on `POST /v3/messages` and we pick an eligible number for you, skipping
	// ineligible ones; if none of your assigned numbers are eligible, you get `409`
	// (no `from` number was ever chosen, so there's no specific number to blame with a
	// `403`).
	//
	// **Published vs unpublished.** A _published_ number is available for your account
	// to use. Only published numbers appear in `GET /v3/phone_numbers`.
	//
	// Unpublished numbers allow `GET` requests. `POST`, `PUT`, `PATCH`, and `DELETE`
	// requests that change a chat return `403` with error code `2033`
	// (`Phone number is unpublished`).
	//
	// A number's existing data is preserved when its status changes to unpublished.
	// Unpublished status alone does not block reads, blocked-handle management, or
	// deletion of your data. Existing authorization, retention, and endpoint rules
	// still apply.
	//
	// Webhook events are suppressed for affected numbers when their publication status
	// is known to be unpublished.
	PhoneNumbers PhoneNumberService
	// Phone Numbers represent the phone numbers assigned to your partner account.
	//
	// Use the list phone numbers endpoint to discover which phone numbers are
	// available for sending messages.
	//
	// When creating chats, listing chats, or sending a voice memo, use one of your
	// assigned phone numbers in the `from` field.
	//
	// **Ineligible numbers.** A number can temporarily lose the ability to deliver
	// messages. While it is in that state, requests that would produce new activity on
	// it — sending a message, creating a chat, reacting, typing, group actions — are
	// rejected with `403` (error code `2027`) before anything is created. Reads keep
	// working, so your existing chats, messages, and history stay available. Omit
	// `from` on `POST /v3/messages` and we pick an eligible number for you, skipping
	// ineligible ones; if none of your assigned numbers are eligible, you get `409`
	// (no `from` number was ever chosen, so there's no specific number to blame with a
	// `403`).
	//
	// **Published vs unpublished.** A _published_ number is available for your account
	// to use. Only published numbers appear in `GET /v3/phone_numbers`.
	//
	// Unpublished numbers allow `GET` requests. `POST`, `PUT`, `PATCH`, and `DELETE`
	// requests that change a chat return `403` with error code `2033`
	// (`Phone number is unpublished`).
	//
	// A number's existing data is preserved when its status changes to unpublished.
	// Unpublished status alone does not block reads, blocked-handle management, or
	// deletion of your data. Existing authorization, retention, and endpoint rules
	// still apply.
	//
	// Webhook events are suppressed for affected numbers when their publication status
	// is known to be unpublished.
	AvailableNumber AvailableNumberService
	// Request a payment from a recipient over iMessage. You create a payment request,
	// send its `checkout_url` to the recipient, and they pay with Apple Pay or card.
	// Funds settle **directly to your own Stripe account** — Linq never holds the
	// money.
	//
	// ## How it works
	//
	//  1. **Create** a payment request with an amount and currency. You get back a
	//     `checkout_url` and a `status` of `requested`.
	//  2. **Send** the `checkout_url` to the recipient as a `link` message part so it
	//     arrives as a tappable card (see _Sending the link_ below).
	//  3. The recipient **pays** on the hosted checkout (Apple Pay App Clip on a
	//     supported iPhone, web checkout everywhere else).
	//  4. You receive a **`payment.succeeded`** webhook and the request's `status`
	//     becomes `succeeded`. Requests you don't collect eventually `expire`.
	//
	// ## Connected accounts (Stripe Standard, direct charges)
	//
	// Payments run on **Stripe Connect Standard accounts** using **direct charges**:
	// the charge is created on _your_ connected account and **you are the merchant of
	// record**. That means the money, the payout schedule, the customer relationship,
	// and the compliance surface are all yours — Linq orchestrates the request and the
	// checkout but is never in the funds flow.
	//
	// **Refunds, disputes, and chargebacks are handled by you, in your own Stripe
	// Dashboard.** Because charges settle directly to your account, Linq has no
	// custody of the funds and cannot issue refunds or contest disputes on your behalf
	// — and there is no refund/dispute endpoint in this API by design. Use the Stripe
	// Dashboard (or the Stripe API on your own account) for the money lifecycle after
	// a payment succeeds.
	//
	// ## Getting set up
	//
	// Open **Agent Pay** in your Linq dashboard
	// (`https://zero.linqapp.com/organization/payments`), click **Connect Stripe**,
	// and complete Stripe's onboarding (business details + a bank account). When your
	// account reaches `charges_enabled`, request creation unlocks; until you connect
	// Stripe, `POST /v3/payment_requests` returns `403`. You can keep collecting even
	// while Stripe finishes background verification.
	//
	// ## Subscriptions
	//
	// Set `mode: subscription` on `POST /v3/payment_requests` to start an
	// **auto-renewing subscription** instead of a one-time charge. Instead of an
	// amount, you pass a `price_id` — an active **recurring Price** on your connected
	// Stripe account (create one in your Stripe Dashboard under Product catalog; if
	// you sell through Stripe Payment Links today, reuse the price your link is built
	// from). The recipient pays the first invoice at the same checkout, and their
	// payment method is saved to the subscription for automatic renewals.
	//
	// The division of labor is deliberate: **Linq handles the first payment, your
	// Stripe account handles the rest.** The request reaches `succeeded` when the
	// first invoice is paid; from then on the subscription lives entirely on your
	// connected account. The response's `stripe` object gives you the join keys —
	// `customer_id` and `subscription_id` — so renewals, plan changes, dunning, and
	// cancellation are managed with your own Stripe Dashboard/API and your own Stripe
	// webhooks. Your `metadata` is stamped on the Customer and Subscription, so
	// correlating in either direction is trivial. There are no renewal webhooks from
	// Linq by design.
	//
	// ### Discounts
	//
	// Pass a `discount` with a **coupon** or **promotion code** from your connected
	// Stripe account to apply it to the subscription. Create either in your Stripe
	// Dashboard under Product catalog → Coupons; Linq only forwards the id.
	//
	// ```json
	//
	//	{
	//	  "mode": "subscription",
	//	  "price_id": "price_1QAbCdEfGhIjKlMn",
	//	  "discount": {
	//	    "coupon": "7fKCMvBh",
	//	    "label": "50% OFF FIRST MONTH"
	//	  }
	//	}
	//
	// ```
	//
	// Stripe applies the coupon and prices the first invoice; the `amount` we return
	// is that invoice's amount due, so a `$50.00/month` price with a
	// 50%-off-first-month coupon comes back as `2500` and the recipient is charged
	// **$25.00** at checkout. A coupon that covers the whole first invoice returns
	// `amount: 0`; checkout shows $0.00 and collects the card for the renewal rather
	// than charging now. Renewals bill at the full price automatically — how long a
	// discount lasts is the coupon's `duration`, enforced by Stripe on your account,
	// and Linq never re-prices anything.
	//
	// Use `promotion_code` instead of `coupon` to apply a promotion code by id
	// (`promo_...`, not the customer-facing code string); pass one or the other, never
	// both.
	//
	// `label` is the customer-facing promotion name displayed at checkout instead of
	// the coupon or promotion code ID. The label is displayed exactly as provided, so
	// include important terms such as "FIRST MONTH" or "FIRST 3 MONTHS" when
	// applicable. These terms are not displayed elsewhere on the checkout screen.
	//
	// If omitted, Stripe uses the coupon's name as the promotion label.
	//
	// ### Free trials
	//
	// Add `trial_period_days` (or a fixed `trial_end` timestamp) to start the
	// subscription with a free trial. The checkout still collects the recipient's
	// payment method — the pay sheet shows "$0 due today" with the first charge date —
	// and saves it to the subscription; Stripe bills it automatically when the trial
	// ends. The request reaches `succeeded` when the card is collected, and the
	// response carries `trial_end`. If the trial would end without a payment method on
	// file, the subscription cancels rather than generating unpayable invoices. Trial
	// lifecycle after checkout (extending, ending early) is managed in your own Stripe
	// account via `stripe.subscription_id`.
	//
	// A subscription request you cancel (or that expires unpaid) cancels the
	// incomplete Stripe subscription — nothing lingers on your account.
	//
	// ## Pre-created customers
	//
	// By default each request stands alone: payment mode attaches no Customer, and
	// subscription mode creates a fresh one. If you already manage Customers on your
	// connected account, pass their id as `customer_id` (`cus_...`) on create — in
	// payment mode the charge lands on that customer's payment history, and in
	// subscription mode the subscription is created on them instead of on a new
	// Customer. The id must reference an existing, non-deleted customer on your
	// connected account or the request fails with `400`. We never modify a customer
	// you pass — no metadata is stamped on it.
	//
	// ## Sending the link
	//
	// Deliver the `checkout_url` as a **`link` message part** via
	// `POST /v3/chats/{chatId}/messages` — it renders as a rich card with your
	// branding (title, amount, image) instead of a bare URL, which converts far
	// better. A `link` part must be the only part in the message. See
	// [Rich Link Previews](/channel/imessage/guides/messaging/sending-messages).
	//
	// On a supported iPhone the link opens an **Apple Pay App Clip** — a native,
	// no-install checkout sheet. Everywhere else (Android, desktop, iPhones without
	// the App Clip yet) the same URL opens the web checkout, so the link always works.
	// The App Clip experience for your payment links is registered automatically by
	// Linq and refreshed whenever you update your payments branding; a newly
	// registered experience can take up to ~24 hours to activate on Apple's side,
	// during which links open the web checkout.
	//
	// ## Sending it as a card instead
	//
	// A `link` part is one way to deliver a request. The other is the **`agentpay`
	// experience**, which sends the same request as a native card in Linq's iMessage
	// app — the amount and reason are drawn in the bubble, and it turns itself into
	// "Paid" in place once the payment succeeds, without a second message.
	//
	// Send it to `POST /v3/chats/{chatId}/messages`:
	//
	// ```json
	//
	//	{
	//	  "message": {
	//	    "experience": {
	//	      "name": "agentpay",
	//	      "action": "request_payment",
	//	      "params": {
	//	        "checkout_url": "https://zero.linqapp.com/pay/acme?session=tok_..."
	//	      }
	//	    }
	//	  }
	//	}
	//
	// ```
	//
	// `checkout_url` is the only required field — pass back exactly what
	// `POST /v3/payment_requests` returned. **The amount and reason are read from that
	// request, never from you**, so the card can never claim a different figure than
	// the checkout will charge. Optional `title` and `note` override the copy only.
	// The link must be one of your own payment requests; another partner's is
	// rejected.
	//
	// The trade-off against a `link` part: a card is an app card, so it is
	// iMessage-only, and recipients without the app see a static version of it. A link
	// works everywhere and is what opens the Apple Pay App Clip. Send whichever suits
	// the conversation — both settle the same payment request and fire the same
	// webhooks.
	//
	// ## Webhooks
	//
	// Subscribe to payment lifecycle events to reconcile server-side rather than
	// polling: `payment.succeeded`, `payment.canceled`, and `payment.expired`. Each
	// event carries the payment request id, amount, currency, and your `metadata`. See
	// [Webhooks](/channel/imessage/guides/webhooks).
	PaymentRequests PaymentRequestService
	// Let an agent pay on a customer's behalf with a single-use virtual card. Connect
	// a customer once, then create a payment — a virtual card is minted scoped to that
	// purchase and the card details are handed back for checkout.
	PaymentProviders PaymentProviderService
	// Let an agent pay on a customer's behalf with a single-use virtual card. Connect
	// a customer once, then create a payment — a virtual card is minted scoped to that
	// purchase and the card details are handed back for checkout.
	PaymentHandles PaymentHandleService
	// Let an agent pay on a customer's behalf with a single-use virtual card. Connect
	// a customer once, then create a payment — a virtual card is minted scoped to that
	// purchase and the card details are handed back for checkout.
	Payments        PaymentService
	LinkConnections LinkConnectionService
	LinkPayments    LinkPaymentService
	// Block handles — phone numbers, email addresses, SMS short codes, or sender IDs.
	// Inbound messages from a blocked handle are dropped before they reach your
	// webhooks, and direct sends to a blocked handle are rejected with `403` (error
	// code `2026`). Group sends that include unblocked members are not restricted.
	BlockedHandles BlockedHandleService
	// An **experience** renders inside Linq's iMessage app as a native card, instead
	// of as text or a link. You invoke one by name; Linq resolves the recipient, mints
	// any session it needs, composes the card and sends it.
	//
	// Send it to `POST /v3/chats/{chatId}/messages`:
	//
	// ```json
	//
	//	{
	//	  "message": {
	//	    "experience": {
	//	      "name": "agentpay",
	//	      "action": "request_payment",
	//	      "params": {
	//	        "checkout_url": "https://zero.linqapp.com/pay/acme?session=tok_..."
	//	      }
	//	    }
	//	  }
	//	}
	//
	// ```
	//
	// The key is `experience` — what you're invoking. Nested under it is its `name`,
	// the action you're invoking on it, and that action's params. A card **is** the
	// whole message on Apple's side, so a message carries either `experience` or
	// `parts`, never both, and an action goes to exactly one recipient.
	//
	// ## What you can invoke
	//
	// | Experience  | Action            | What the customer sees                                                                        |
	// | ----------- | ----------------- | --------------------------------------------------------------------------------------------- |
	// | `agentpay`  | `request_payment` | A payment request they can pay in the app. Turns itself into "Paid" in place once it settles. |
	// | `agentcard` | `attach_card`     | A prompt to add a card to their wallet.                                                       |
	// | `agentcard` | `approve_card`    | A passkey approval for a virtual card.                                                        |
	// | `link`      | `open`            | A card that opens a URL you supply.                                                           |
	//
	// `GET /v3/experiences` is the list to build against, with every action and the
	// fields each accepts — anything not described there is unsupported. Fields are
	// display copy unless documented otherwise.
	//
	// ## Params are checked before the card is sent
	//
	// Unknown fields are **rejected rather than ignored**, so copy that would never
	// have rendered fails for you now instead of arriving wrong on somebody's phone.
	// Some fields are read rather than sent: `agentpay`'s `request_payment` takes only
	// a `checkout_url` and resolves the amount and reason from that payment request,
	// so a card can never claim a figure the checkout will not charge.
	//
	// Cards are **iMessage-only**. Recipients without the app see a static version
	// built from the same copy; SMS and RCS recipients cannot receive one at all
	// (error codes 2018 and 4005).
	//
	// ## Link cards expire
	//
	// A `link` card opens for **1 hour** after it is sent by default. After that, the
	// recipient sees "This link is invalid or no longer available." The expiry can be
	// extended for your account on request (up to 30 days); it applies to cards sent
	// after the change.
	Experiences ExperienceService
	// ## SIP configuration
	//
	// Your Linq representative provides the signaling and media IP ranges and ports to
	// allow through your firewall during onboarding.
	//
	// Set `primary_uri` to your endpoint as scheme + host — `sips:` for TLS or `sip:`
	// for UDP, with no user part (we add it). Each call arrives at your endpoint as:
	//
	// ```
	// sip:<called-number>@<your-host>
	// ```
	//
	// so you can route on the dialed number. The caller's number is in the `From`
	// header in E.164.
	SipProfiles SipProfileService
	// Read the carrier (BYOC) voice calls received on your phone numbers. Each record
	// is the durable form of the `call_voice.*` webhooks for that call and shares the
	// same `id`, so you can look a call up by the id a webhook delivered. See SIP
	// Profiles for routing inbound calls to your endpoint.
	CallVoice CallVoiceService
	// Webhook Subscriptions allow you to receive real-time notifications when events
	// occur on your account.
	//
	// Configure webhook endpoints to receive events such as messages sent/received,
	// delivery status changes, reactions, typing indicators, and more.
	//
	// Failed deliveries (5xx, 429, network errors) are retried with exponential
	// backoff for up to 1 hour. Each event includes a unique ID for deduplication.
	//
	// ## Webhook Headers
	//
	// All webhook requests include two sets of headers. **If you have an existing
	// integration using the `X-Webhook-*` headers, nothing changes** — those headers
	// are still sent on every delivery and work exactly as before. The new `webhook-*`
	// headers follow the
	// [Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks)
	// specification. You can safely ignore them if your current verification code
	// works and you don't want to use this convention.
	//
	// ### Standard Webhooks Headers (Recommended)
	//
	// Used by [our SDK](https://github.com/linq-team/linq-node) and any
	// [Standard Webhooks library](https://github.com/standard-webhooks/standard-webhooks).
	//
	// | Header              | Description                                        |
	// | ------------------- | -------------------------------------------------- |
	// | `webhook-id`        | Unique event identifier (use as idempotency key)   |
	// | `webhook-timestamp` | Unix timestamp (seconds) when the webhook was sent |
	// | `webhook-signature` | Standard Webhooks signature (`v1,{base64}` format) |
	//
	// ### Legacy Headers (Deprecated)
	//
	// Still sent on every delivery for backwards compatibility. Existing verification
	// code using these headers continues to work — no changes required.
	//
	// | Header                      | Description                                        |
	// | --------------------------- | -------------------------------------------------- |
	// | `X-Webhook-Event`           | _(deprecated)_ Event type (e.g., `message.sent`)   |
	// | `X-Webhook-Subscription-ID` | _(deprecated)_ Webhook subscription ID             |
	// | `X-Webhook-Timestamp`       | _(deprecated)_ Unix timestamp (seconds)            |
	// | `X-Webhook-Signature`       | _(deprecated)_ HMAC-SHA256 signature (hex-encoded) |
	//
	// ## Signing Secrets
	//
	// Signing secrets use the Standard Webhooks format: a `whsec_` prefix followed by
	// base64-encoded random bytes (e.g.,
	// `whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw7Jxx2Oll+OE=`).
	//
	// Strip the `whsec_` prefix and base64-decode the remainder to get the raw key
	// bytes.
	//
	// ## Verifying Webhook Signatures
	//
	// Webhooks are signed following the
	// [Standard Webhooks specification](https://github.com/standard-webhooks/standard-webhooks).
	// You can use any
	// [Standard Webhooks library](https://github.com/standard-webhooks/standard-webhooks)
	// to verify signatures, or implement verification manually:
	//
	// **Signed content:** `{webhook-id}.{webhook-timestamp}.{body}`
	//
	// **Verification Steps:**
	//
	//  1. Extract the `webhook-id`, `webhook-timestamp`, and `webhook-signature`
	//     headers
	//  2. Reject if the timestamp is more than 5 minutes old (replay protection)
	//  3. Get the raw request body bytes (do not parse and re-serialize)
	//  4. Construct signed content: `"{webhook-id}.{webhook-timestamp}.{body}"`
	//  5. Strip the `whsec_` prefix from your secret and base64-decode to get key bytes
	//  6. Compute HMAC-SHA256 using the key bytes over the signed content
	//  7. Base64-encode the result and compare with the value after `v1,` in
	//     `webhook-signature`
	//  8. Use constant-time comparison to prevent timing attacks
	//
	// **Example (Python):**
	//
	// ```python
	// import base64, hmac, hashlib
	//
	// def verify_webhook(secret, body, headers):
	//
	//	msg_id = headers['webhook-id']
	//	timestamp = headers['webhook-timestamp']
	//	signature = headers['webhook-signature']
	//
	//	secret_str = secret.removeprefix('whsec_')
	//	key = base64.b64decode(secret_str)
	//
	//	signed_content = f"{msg_id}.{timestamp}.{body}"
	//	expected = base64.b64encode(
	//	    hmac.new(key, signed_content.encode(), hashlib.sha256).digest()
	//	).decode()
	//
	//	for sig in signature.split(' '):
	//	    if sig.startswith('v1,') and hmac.compare_digest(expected, sig[3:]):
	//	        return True
	//	return False
	//
	// ```
	//
	// **Example (Node.js):**
	//
	// ```javascript
	// const crypto = require("crypto");
	//
	//	function verifyWebhook(secret, rawBody, headers) {
	//	  const msgId = headers["webhook-id"];
	//	  const timestamp = headers["webhook-timestamp"];
	//	  const signature = headers["webhook-signature"];
	//
	//	  const secretStr = secret.startsWith("whsec_") ? secret.slice(6) : secret;
	//	  const keyBytes = Buffer.from(secretStr, "base64");
	//	  const signedContent = `${msgId}.${timestamp}.${rawBody}`;
	//	  const expected = crypto
	//	    .createHmac("sha256", keyBytes)
	//	    .update(signedContent)
	//	    .digest("base64");
	//
	//	  return signature.split(" ").some((sig) => {
	//	    if (!sig.startsWith("v1,")) return false;
	//	    try {
	//	      return crypto.timingSafeEqual(
	//	        Buffer.from(expected, "base64"),
	//	        Buffer.from(sig.slice(3), "base64")
	//	      );
	//	    } catch {
	//	      return false;
	//	    }
	//	  });
	//	}
	//
	// ```
	//
	// **Security Best Practices:**
	//
	//   - Reject webhooks with timestamps older than 5 minutes to prevent replay attacks
	//   - Always use constant-time comparison for signature verification
	//   - Store your signing secret securely (e.g., environment variable, secrets
	//     manager)
	//   - Return a 2xx status code quickly, then process the webhook asynchronously
	WebhookEvents WebhookEventService
	// Webhook Subscriptions allow you to receive real-time notifications when events
	// occur on your account.
	//
	// Configure webhook endpoints to receive events such as messages sent/received,
	// delivery status changes, reactions, typing indicators, and more.
	//
	// Failed deliveries (5xx, 429, network errors) are retried with exponential
	// backoff for up to 1 hour. Each event includes a unique ID for deduplication.
	//
	// ## Webhook Headers
	//
	// All webhook requests include two sets of headers. **If you have an existing
	// integration using the `X-Webhook-*` headers, nothing changes** — those headers
	// are still sent on every delivery and work exactly as before. The new `webhook-*`
	// headers follow the
	// [Standard Webhooks](https://github.com/standard-webhooks/standard-webhooks)
	// specification. You can safely ignore them if your current verification code
	// works and you don't want to use this convention.
	//
	// ### Standard Webhooks Headers (Recommended)
	//
	// Used by [our SDK](https://github.com/linq-team/linq-node) and any
	// [Standard Webhooks library](https://github.com/standard-webhooks/standard-webhooks).
	//
	// | Header              | Description                                        |
	// | ------------------- | -------------------------------------------------- |
	// | `webhook-id`        | Unique event identifier (use as idempotency key)   |
	// | `webhook-timestamp` | Unix timestamp (seconds) when the webhook was sent |
	// | `webhook-signature` | Standard Webhooks signature (`v1,{base64}` format) |
	//
	// ### Legacy Headers (Deprecated)
	//
	// Still sent on every delivery for backwards compatibility. Existing verification
	// code using these headers continues to work — no changes required.
	//
	// | Header                      | Description                                        |
	// | --------------------------- | -------------------------------------------------- |
	// | `X-Webhook-Event`           | _(deprecated)_ Event type (e.g., `message.sent`)   |
	// | `X-Webhook-Subscription-ID` | _(deprecated)_ Webhook subscription ID             |
	// | `X-Webhook-Timestamp`       | _(deprecated)_ Unix timestamp (seconds)            |
	// | `X-Webhook-Signature`       | _(deprecated)_ HMAC-SHA256 signature (hex-encoded) |
	//
	// ## Signing Secrets
	//
	// Signing secrets use the Standard Webhooks format: a `whsec_` prefix followed by
	// base64-encoded random bytes (e.g.,
	// `whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw7Jxx2Oll+OE=`).
	//
	// Strip the `whsec_` prefix and base64-decode the remainder to get the raw key
	// bytes.
	//
	// ## Verifying Webhook Signatures
	//
	// Webhooks are signed following the
	// [Standard Webhooks specification](https://github.com/standard-webhooks/standard-webhooks).
	// You can use any
	// [Standard Webhooks library](https://github.com/standard-webhooks/standard-webhooks)
	// to verify signatures, or implement verification manually:
	//
	// **Signed content:** `{webhook-id}.{webhook-timestamp}.{body}`
	//
	// **Verification Steps:**
	//
	//  1. Extract the `webhook-id`, `webhook-timestamp`, and `webhook-signature`
	//     headers
	//  2. Reject if the timestamp is more than 5 minutes old (replay protection)
	//  3. Get the raw request body bytes (do not parse and re-serialize)
	//  4. Construct signed content: `"{webhook-id}.{webhook-timestamp}.{body}"`
	//  5. Strip the `whsec_` prefix from your secret and base64-decode to get key bytes
	//  6. Compute HMAC-SHA256 using the key bytes over the signed content
	//  7. Base64-encode the result and compare with the value after `v1,` in
	//     `webhook-signature`
	//  8. Use constant-time comparison to prevent timing attacks
	//
	// **Example (Python):**
	//
	// ```python
	// import base64, hmac, hashlib
	//
	// def verify_webhook(secret, body, headers):
	//
	//	msg_id = headers['webhook-id']
	//	timestamp = headers['webhook-timestamp']
	//	signature = headers['webhook-signature']
	//
	//	secret_str = secret.removeprefix('whsec_')
	//	key = base64.b64decode(secret_str)
	//
	//	signed_content = f"{msg_id}.{timestamp}.{body}"
	//	expected = base64.b64encode(
	//	    hmac.new(key, signed_content.encode(), hashlib.sha256).digest()
	//	).decode()
	//
	//	for sig in signature.split(' '):
	//	    if sig.startswith('v1,') and hmac.compare_digest(expected, sig[3:]):
	//	        return True
	//	return False
	//
	// ```
	//
	// **Example (Node.js):**
	//
	// ```javascript
	// const crypto = require("crypto");
	//
	//	function verifyWebhook(secret, rawBody, headers) {
	//	  const msgId = headers["webhook-id"];
	//	  const timestamp = headers["webhook-timestamp"];
	//	  const signature = headers["webhook-signature"];
	//
	//	  const secretStr = secret.startsWith("whsec_") ? secret.slice(6) : secret;
	//	  const keyBytes = Buffer.from(secretStr, "base64");
	//	  const signedContent = `${msgId}.${timestamp}.${rawBody}`;
	//	  const expected = crypto
	//	    .createHmac("sha256", keyBytes)
	//	    .update(signedContent)
	//	    .digest("base64");
	//
	//	  return signature.split(" ").some((sig) => {
	//	    if (!sig.startsWith("v1,")) return false;
	//	    try {
	//	      return crypto.timingSafeEqual(
	//	        Buffer.from(expected, "base64"),
	//	        Buffer.from(sig.slice(3), "base64")
	//	      );
	//	    } catch {
	//	      return false;
	//	    }
	//	  });
	//	}
	//
	// ```
	//
	// **Security Best Practices:**
	//
	//   - Reject webhooks with timestamps older than 5 minutes to prevent replay attacks
	//   - Always use constant-time comparison for signature verification
	//   - Store your signing secret securely (e.g., environment variable, secrets
	//     manager)
	//   - Return a 2xx status code quickly, then process the webhook asynchronously
	WebhookSubscriptions WebhookSubscriptionService
	Webhooks             WebhookService
	// Check whether a recipient address supports iMessage or RCS before sending a
	// message.
	Capability CapabilityService
	// Contact Card lets you set and share your contact information (name and profile
	// photo) with chat participants via iMessage Name and Photo Sharing.
	//
	// Use `POST /v3/contact_card` to create or update a card for a phone number. Use
	// `PATCH /v3/contact_card` to update an existing active card. Use
	// `GET /v3/contact_card` to retrieve the active card(s) for your partner account.
	//
	// **Sharing behavior:** Sharing may not take effect in every chat due to
	// limitations outside our control. We recommend calling the share endpoint once
	// per day, after the first outbound activity.
	ContactCard ContactCardService
}

// DefaultClientOptions read from the environment (LINQ_API_V3_API_KEY,
// LINQ_WEBHOOK_SECRET, LINQ_API_V3_BASE_URL). This should be used to initialize
// new clients.
func DefaultClientOptions() []option.RequestOption {
	defaults := []option.RequestOption{option.WithHTTPClient(defaultHTTPClient()), option.WithEnvironmentProduction()}
	if o, ok := os.LookupEnv("LINQ_API_V3_BASE_URL"); ok {
		defaults = append(defaults, option.WithBaseURL(o))
	}
	if o, ok := os.LookupEnv("LINQ_API_V3_API_KEY"); ok {
		defaults = append(defaults, option.WithAPIKey(o))
	}
	if o, ok := os.LookupEnv("LINQ_WEBHOOK_SECRET"); ok {
		defaults = append(defaults, option.WithWebhookSecret(o))
	}
	if o, ok := os.LookupEnv("LINQ_API_V3_CUSTOM_HEADERS"); ok {
		for _, line := range strings.Split(o, "\n") {
			colon := strings.Index(line, ":")
			if colon >= 0 {
				defaults = append(defaults, option.WithHeader(strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])))
			}
		}
	}
	return defaults
}

// NewClient generates a new client with the default option read from the
// environment (LINQ_API_V3_API_KEY, LINQ_WEBHOOK_SECRET, LINQ_API_V3_BASE_URL).
// The option passed in as arguments are applied after these default arguments, and
// all option will be passed down to the services and requests that this client
// makes.
func NewClient(opts ...option.RequestOption) (r Client) {
	opts = append(DefaultClientOptions(), opts...)

	r = Client{Options: opts}

	r.Chats = NewChatService(opts...)
	r.Messages = NewMessageService(opts...)
	r.Attachments = NewAttachmentService(opts...)
	r.Phonenumbers = NewPhonenumberService(opts...)
	r.PhoneNumbers = NewPhoneNumberService(opts...)
	r.AvailableNumber = NewAvailableNumberService(opts...)
	r.PaymentRequests = NewPaymentRequestService(opts...)
	r.PaymentProviders = NewPaymentProviderService(opts...)
	r.PaymentHandles = NewPaymentHandleService(opts...)
	r.Payments = NewPaymentService(opts...)
	r.LinkConnections = NewLinkConnectionService(opts...)
	r.LinkPayments = NewLinkPaymentService(opts...)
	r.BlockedHandles = NewBlockedHandleService(opts...)
	r.Experiences = NewExperienceService(opts...)
	r.SipProfiles = NewSipProfileService(opts...)
	r.CallVoice = NewCallVoiceService(opts...)
	r.WebhookEvents = NewWebhookEventService(opts...)
	r.WebhookSubscriptions = NewWebhookSubscriptionService(opts...)
	r.Webhooks = NewWebhookService(opts...)
	r.Capability = NewCapabilityService(opts...)
	r.ContactCard = NewContactCardService(opts...)

	return
}

// Execute makes a request with the given context, method, URL, request params,
// response, and request options. This is useful for hitting undocumented endpoints
// while retaining the base URL, auth, retries, and other options from the client.
//
// If a byte slice or an [io.Reader] is supplied to params, it will be used as-is
// for the request body.
//
// The params is by default serialized into the body using [encoding/json]. If your
// type implements a MarshalJSON function, it will be used instead to serialize the
// request. If a URLQuery method is implemented, the returned [url.Values] will be
// used as query strings to the url.
//
// If your params struct uses [param.Field], you must provide either [MarshalJSON],
// [URLQuery], and/or [MarshalForm] functions. It is undefined behavior to use a
// struct uses [param.Field] without specifying how it is serialized.
//
// Any "…Params" object defined in this library can be used as the request
// argument. Note that 'path' arguments will not be forwarded into the url.
//
// The response body will be deserialized into the res variable, depending on its
// type:
//
//   - A pointer to a [*http.Response] is populated by the raw response.
//   - A pointer to a byte array will be populated with the contents of the request
//     body.
//   - A pointer to any other type uses this library's default JSON decoding, which
//     respects UnmarshalJSON if it is defined on the type.
//   - A nil value will not read the response body.
//
// For even greater flexibility, see [option.WithResponseInto] and
// [option.WithResponseBodyInto].
func (r *Client) Execute(ctx context.Context, method string, path string, params any, res any, opts ...option.RequestOption) error {
	opts = slices.Concat(r.Options, opts)
	return requestconfig.ExecuteNewRequest(ctx, method, path, params, res, opts...)
}

// Get makes a GET request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Get(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodGet, path, params, res, opts...)
}

// Post makes a POST request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Post(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPost, path, params, res, opts...)
}

// Put makes a PUT request with the given URL, params, and optionally deserializes
// to a response. See [Execute] documentation on the params and response.
func (r *Client) Put(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPut, path, params, res, opts...)
}

// Patch makes a PATCH request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Patch(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodPatch, path, params, res, opts...)
}

// Delete makes a DELETE request with the given URL, params, and optionally
// deserializes to a response. See [Execute] documentation on the params and
// response.
func (r *Client) Delete(ctx context.Context, path string, params any, res any, opts ...option.RequestOption) error {
	return r.Execute(ctx, http.MethodDelete, path, params, res, opts...)
}
