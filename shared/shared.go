// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package shared

import (
	"encoding/json"
	"time"

	"github.com/linq-team/linq-go/internal/apijson"
	"github.com/linq-team/linq-go/packages/param"
	"github.com/linq-team/linq-go/packages/respjson"
)

// aliased to make [param.APIUnion] private when embedding
type paramUnion = param.APIUnion

// aliased to make [param.APIObject] private when embedding
type paramObj = param.APIObject

type ChatHandle struct {
	// Unique identifier for this handle
	ID string `json:"id" api:"required" format:"uuid"`
	// Phone number (E.164) or email address of the participant
	Handle string `json:"handle" api:"required"`
	// When this participant joined the chat
	JoinedAt time.Time `json:"joined_at" api:"required" format:"date-time"`
	// Messaging service type. Where this names the transport a message used, it is
	// per-message: a chat's own `service` can differ from a message in it, and Apple
	// can downgrade an individual message.
	//
	// Any of "iMessage", "SMS", "RCS".
	Service ServiceType `json:"service" api:"required"`
	// Whether this handle belongs to the sender (your phone number)
	IsMe bool `json:"is_me" api:"nullable"`
	// When they left (if applicable)
	LeftAt time.Time `json:"left_at" api:"nullable" format:"date-time"`
	// The kind of line: `iMessage` for an iMessage-capable line, `RCS` for an RCS-only
	// line, which sends RCS and SMS but never iMessage. Same values as the `type`
	// parameter on `GET /v3/available_number`. A property of the line itself, so
	// unlike `service` it does not change with the conversation: an iMessage-capable
	// line can still carry an RCS or SMS conversation.
	//
	// Any of "iMessage", "RCS".
	LineType ChatHandleLineType `json:"line_type"`
	// Participant status
	//
	// Any of "active", "left", "removed".
	Status ChatHandleStatus `json:"status" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Handle      respjson.Field
		JoinedAt    respjson.Field
		Service     respjson.Field
		IsMe        respjson.Field
		LeftAt      respjson.Field
		LineType    respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ChatHandle) RawJSON() string { return r.JSON.raw }
func (r *ChatHandle) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The kind of line: `iMessage` for an iMessage-capable line, `RCS` for an RCS-only
// line, which sends RCS and SMS but never iMessage. Same values as the `type`
// parameter on `GET /v3/available_number`. A property of the line itself, so
// unlike `service` it does not change with the conversation: an iMessage-capable
// line can still carry an RCS or SMS conversation.
type ChatHandleLineType string

const (
	ChatHandleLineTypeIMessage ChatHandleLineType = "iMessage"
	ChatHandleLineTypeRCS      ChatHandleLineType = "RCS"
)

// Participant status
type ChatHandleStatus string

const (
	ChatHandleStatusActive  ChatHandleStatus = "active"
	ChatHandleStatusLeft    ChatHandleStatus = "left"
	ChatHandleStatusRemoved ChatHandleStatus = "removed"
)

// One sticker image placed inside the text of a part: `id`, `url` and the image
// details.
type InlineStickerResponse struct {
	// Character range `[start, end)` in `value` that the sticker replaces. Those
	// characters are hidden on iMessage and sent as written on SMS and RCS.
	// _Characters are measured as UTF-16 code units. Most characters count as 1; some
	// emoji count as 2._
	Range []int64 `json:"range" api:"required"`
	// Attachment ID of the sticker image.
	ID string `json:"id" api:"nullable" format:"uuid"`
	// Filename of the sticker
	FileName string `json:"file_name" api:"nullable"`
	// MIME type of the sticker image
	MimeType string `json:"mime_type" api:"nullable"`
	// URL for downloading the sticker image. Permanent for a normal upload; a
	// time-limited signed URL when the image is an ephemeral attachment.
	URL string `json:"url" api:"nullable" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Range       respjson.Field
		ID          respjson.Field
		FileName    respjson.Field
		MimeType    respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InlineStickerResponse) RawJSON() string { return r.JSON.raw }
func (r *InlineStickerResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A rich link preview part
type LinkPartResponse struct {
	// Reactions on this message part
	Reactions []Reaction `json:"reactions" api:"required"`
	// Indicates this is a rich link preview part
	//
	// Any of "link".
	Type LinkPartResponseType `json:"type" api:"required"`
	// The URL
	Value string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reactions   respjson.Field
		Type        respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r LinkPartResponse) RawJSON() string { return r.JSON.raw }
func (r *LinkPartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a rich link preview part
type LinkPartResponseType string

const (
	LinkPartResponseTypeLink LinkPartResponseType = "link"
)

// A media attachment part
type MediaPartResponse struct {
	// Unique attachment identifier
	ID string `json:"id" api:"required" format:"uuid"`
	// Filename of the attachment. On iMessage lines, an inbound HEIC, HEIF or TIFF
	// image converted to JPEG ends in `.jpeg`, and a CAF voice memo converted to M4A
	// ends in `.m4a`.
	Filename string `json:"filename" api:"required"`
	// MIME type of the file as delivered. Inbound HEIC, HEIF and TIFF images are
	// converted to `image/jpeg` on iMessage lines. See
	// [Receiving Images and Audio](/channel/imessage/api/resources/attachments#receiving-images-and-audio).
	MimeType string `json:"mime_type" api:"required"`
	// Reactions on this message part
	Reactions []Reaction `json:"reactions" api:"required"`
	// File size in bytes
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// Indicates this is a media attachment part
	//
	// Any of "media".
	Type MediaPartResponseType `json:"type" api:"required"`
	// Presigned URL for downloading the attachment (expires in 1 hour).
	URL string `json:"url" api:"required" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Filename    respjson.Field
		MimeType    respjson.Field
		Reactions   respjson.Field
		SizeBytes   respjson.Field
		Type        respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MediaPartResponse) RawJSON() string { return r.JSON.raw }
func (r *MediaPartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a media attachment part
type MediaPartResponseType string

const (
	MediaPartResponseTypeMedia MediaPartResponseType = "media"
)

type Reaction struct {
	Handle ChatHandle `json:"handle" api:"required"`
	// Whether this reaction is from the current user
	IsMe bool `json:"is_me" api:"required"`
	// Type of reaction. Standard iMessage tapbacks are love, like, dislike, laugh,
	// emphasize, question. Custom tapbacks have type "custom": an emoji tapback
	// carries the emoji in the custom_emoji field, and an image tapback carries the
	// image in the sticker field. Sticker reactions have type "sticker" with sticker
	// attachment details in the sticker field.
	//
	// Any of "love", "like", "dislike", "laugh", "emphasize", "question", "custom",
	// "sticker".
	Type ReactionType `json:"type" api:"required"`
	// Identifier for this reaction, the same value as `reaction_id` on the
	// `reaction.added` and `reaction.removed` webhooks. Changing a tapback keeps the
	// same id. Pass it to `PATCH /v3/messages/{messageId}/reactions/{reactionId}` to
	// move a sticker.
	//
	// Stickers placed before this API shipped can be read but not moved: the
	// device-side reference needed to reposition them was never recorded, so `PATCH`
	// returns 404 for those.
	ID string `json:"id" format:"uuid"`
	// Custom emoji if type is "custom" and the tapback is an emoji, null otherwise
	CustomEmoji string `json:"custom_emoji" api:"nullable"`
	// The image when type is "sticker", or when type is "custom" and the tapback is an
	// image. Null otherwise.
	Sticker ReactionSticker `json:"sticker" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Handle      respjson.Field
		IsMe        respjson.Field
		Type        respjson.Field
		ID          respjson.Field
		CustomEmoji respjson.Field
		Sticker     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Reaction) RawJSON() string { return r.JSON.raw }
func (r *Reaction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The image when type is "sticker", or when type is "custom" and the tapback is an
// image. Null otherwise.
type ReactionSticker struct {
	// Filename of the sticker
	FileName string `json:"file_name"`
	// Sticker image height in pixels
	Height int64 `json:"height"`
	// MIME type of the sticker image
	MimeType string `json:"mime_type"`
	// Presigned URL for downloading the sticker image (expires in 1 hour).
	URL string `json:"url" format:"uri"`
	// Sticker image width in pixels
	Width int64 `json:"width"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FileName    respjson.Field
		Height      respjson.Field
		MimeType    respjson.Field
		URL         respjson.Field
		Width       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReactionSticker) RawJSON() string { return r.JSON.raw }
func (r *ReactionSticker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of reaction. Standard iMessage tapbacks are love, like, dislike, laugh,
// emphasize, question. Custom tapbacks have type "custom": an emoji tapback
// carries the emoji in the custom_emoji field, and an image tapback carries the
// image in the sticker field. Sticker reactions have type "sticker" with sticker
// attachment details in the sticker field.
type ReactionType string

const (
	ReactionTypeLove      ReactionType = "love"
	ReactionTypeLike      ReactionType = "like"
	ReactionTypeDislike   ReactionType = "dislike"
	ReactionTypeLaugh     ReactionType = "laugh"
	ReactionTypeEmphasize ReactionType = "emphasize"
	ReactionTypeQuestion  ReactionType = "question"
	ReactionTypeCustom    ReactionType = "custom"
	ReactionTypeSticker   ReactionType = "sticker"
)

// Messaging service type. Where this names the transport a message used, it is
// per-message: a chat's own `service` can differ from a message in it, and Apple
// can downgrade an individual message.
type ServiceType string

const (
	ServiceTypeIMessage ServiceType = "iMessage"
	ServiceTypeSMS      ServiceType = "SMS"
	ServiceTypeRCS      ServiceType = "RCS"
)

type TextDecoration struct {
	// Character range `[start, end)` in the `value` string where the decoration
	// applies. `start` is inclusive, `end` is exclusive. _Characters are measured as
	// UTF-16 code units. Most characters count as 1; some emoji count as 2._
	Range []int64 `json:"range" api:"required"`
	// Animated text effect to apply. Mutually exclusive with `style`.
	//
	// Any of "big", "small", "shake", "nod", "explode", "ripple", "bloom", "jitter".
	Animation TextDecorationAnimation `json:"animation"`
	// Text style to apply. Mutually exclusive with `animation`.
	//
	// Any of "bold", "italic", "strikethrough", "underline".
	Style TextDecorationStyle `json:"style"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Range       respjson.Field
		Animation   respjson.Field
		Style       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TextDecoration) RawJSON() string { return r.JSON.raw }
func (r *TextDecoration) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this TextDecoration to a TextDecorationParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// TextDecorationParam.Overrides()
func (r TextDecoration) ToParam() TextDecorationParam {
	return param.Override[TextDecorationParam](json.RawMessage(r.RawJSON()))
}

// Animated text effect to apply. Mutually exclusive with `style`.
type TextDecorationAnimation string

const (
	TextDecorationAnimationBig     TextDecorationAnimation = "big"
	TextDecorationAnimationSmall   TextDecorationAnimation = "small"
	TextDecorationAnimationShake   TextDecorationAnimation = "shake"
	TextDecorationAnimationNod     TextDecorationAnimation = "nod"
	TextDecorationAnimationExplode TextDecorationAnimation = "explode"
	TextDecorationAnimationRipple  TextDecorationAnimation = "ripple"
	TextDecorationAnimationBloom   TextDecorationAnimation = "bloom"
	TextDecorationAnimationJitter  TextDecorationAnimation = "jitter"
)

// Text style to apply. Mutually exclusive with `animation`.
type TextDecorationStyle string

const (
	TextDecorationStyleBold          TextDecorationStyle = "bold"
	TextDecorationStyleItalic        TextDecorationStyle = "italic"
	TextDecorationStyleStrikethrough TextDecorationStyle = "strikethrough"
	TextDecorationStyleUnderline     TextDecorationStyle = "underline"
)

// The property Range is required.
type TextDecorationParam struct {
	// Character range `[start, end)` in the `value` string where the decoration
	// applies. `start` is inclusive, `end` is exclusive. _Characters are measured as
	// UTF-16 code units. Most characters count as 1; some emoji count as 2._
	Range []int64 `json:"range,omitzero" api:"required"`
	// Animated text effect to apply. Mutually exclusive with `style`.
	//
	// Any of "big", "small", "shake", "nod", "explode", "ripple", "bloom", "jitter".
	Animation TextDecorationAnimation `json:"animation,omitzero"`
	// Text style to apply. Mutually exclusive with `animation`.
	//
	// Any of "bold", "italic", "strikethrough", "underline".
	Style TextDecorationStyle `json:"style,omitzero"`
	paramObj
}

func (r TextDecorationParam) MarshalJSON() (data []byte, err error) {
	type shadow TextDecorationParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *TextDecorationParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A text message part
type TextPartResponse struct {
	// Reactions on this message part
	Reactions []Reaction `json:"reactions" api:"required"`
	// Indicates this is a text message part
	//
	// Any of "text".
	Type TextPartResponseType `json:"type" api:"required"`
	// The text content
	Value string `json:"value" api:"required"`
	// Stickers placed inside the text, in the order they appear in `value`. `null`
	// when the part has none.
	//
	// Set on messages sent with `inline_stickers`. An inline sticker received over
	// iMessage currently arrives as a separate media part.
	InlineStickers []InlineStickerResponse `json:"inline_stickers" api:"nullable"`
	// DEPRECATED: Use `mentions` instead. Handle (E.164 phone number or Apple ID
	// email) of the **first** mention on this part. A part may carry several mentions;
	// this field shows only the first in `value` order, so it cannot be used to
	// determine whether a given participant was mentioned. `null` when the part
	// carries no mention.
	//
	// Deprecated: deprecated
	Mention string `json:"mention" api:"nullable"`
	// DEPRECATED: Use `mentions[].range` instead. Character range `[start, end)` in
	// `value` highlighted as the **first** mention only. `null` when the range was
	// omitted (the whole `value` is highlighted) or the part carries no mention.
	// _Characters are measured as UTF-16 code units. Most characters count as 1; some
	// emoji count as 2._
	//
	// Deprecated: deprecated
	MentionRange []int64 `json:"mention_range" api:"nullable"`
	// Every mention on this part, in the order they appear in `value`. `null` when the
	// part carries no mention. A part can carry several mentions of different people —
	// check `is_me` to tell whether this line was one of them.
	//
	// Only iMessage carries mentions. On a received message this is populated when the
	// sender was on iMessage; SMS and RCS have no way to mark a mention, so a message
	// from an SMS or RCS participant arrives as plain text with `mentions` null, even
	// in a group where other participants are on iMessage.
	Mentions []TextPartResponseMention `json:"mentions" api:"nullable"`
	// Text decorations applied to character ranges in the value
	TextDecorations []TextDecoration `json:"text_decorations" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reactions       respjson.Field
		Type            respjson.Field
		Value           respjson.Field
		InlineStickers  respjson.Field
		Mention         respjson.Field
		MentionRange    respjson.Field
		Mentions        respjson.Field
		TextDecorations respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TextPartResponse) RawJSON() string { return r.JSON.raw }
func (r *TextPartResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Indicates this is a text message part
type TextPartResponseType string

const (
	TextPartResponseTypeText TextPartResponseType = "text"
)

// One mention on a text part — who was mentioned, and which characters of `value`
// are the mention. A part carries one of these per mention, in the order they
// appear in the text, so a message naming two people has two entries.
type TextPartResponseMention struct {
	// Address of the mentioned participant, exactly as the device recorded it — an
	// E.164 phone number or an email address.
	Handle string `json:"handle" api:"required"`
	// Whether the mentioned participant is this line.
	IsMe bool `json:"is_me" api:"required"`
	// Character range `[start, end)` in `value` highlighted as this mention.
	// _Characters are measured as UTF-16 code units. Most characters count as 1; some
	// emoji count as 2._
	Range []int64 `json:"range" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Handle      respjson.Field
		IsMe        respjson.Field
		Range       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r TextPartResponseMention) RawJSON() string { return r.JSON.raw }
func (r *TextPartResponseMention) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
