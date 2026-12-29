// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package linqgo

import (
	"context"
	"net/http"
	"slices"

	"github.com/linq-team/linq-go/internal/apijson"
	shimjson "github.com/linq-team/linq-go/internal/encoding/json"
	"github.com/linq-team/linq-go/internal/requestconfig"
	"github.com/linq-team/linq-go/option"
	"github.com/linq-team/linq-go/packages/param"
	"github.com/linq-team/linq-go/packages/respjson"
)

// Check whether a recipient address supports iMessage or RCS before sending a
// message.
//
// CapabilityService contains methods and other services that help with interacting
// with the linq-api-v3 API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCapabilityService] method instead.
type CapabilityService struct {
	Options []option.RequestOption
}

// NewCapabilityService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCapabilityService(opts ...option.RequestOption) (r CapabilityService) {
	r = CapabilityService{}
	r.Options = opts
	return
}

// Check whether a recipient address (phone number or email) is reachable via
// iMessage.
//
// The check always runs from an iMessage line. Without `from`, it uses one of your
// iMessage lines in the same environment as the API token making the request. An
// RCS line passed as `from` is rejected with a `400`. If you have no iMessage line
// to check from, the response is a `403`.
func (r *CapabilityService) CheckIMessage(ctx context.Context, body CapabilityCheckIMessageParams, opts ...option.RequestOption) (res *HandleCheckResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v3/capability/check_imessage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Check whether a recipient address (phone number) supports RCS messaging.
//
// `address` must be an E.164 phone number. RCS has no email addressing, so an
// email is rejected with a `400` rather than attempted.
//
// A `200` means the check ran and the answer is about the **recipient**. A `503`
// means the check could not produce an answer because of a fault on the **sender**
// line — `4004` (RCS not turned on for the line), `4009` (line has no RCS
// account), or `4010` (the check could not run). Treat all three as "unknown",
// never as "the recipient does not support RCS", and do not cache them as a
// negative result.
func (r *CapabilityService) CheckRCS(ctx context.Context, body CapabilityCheckRCSParams, opts ...option.RequestOption) (res *HandleCheckResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v3/capability/check_rcs"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// The property Address is required.
type HandleCheckParam struct {
	// The recipient address to check. `check_imessage` accepts an E.164 phone number
	// or an email address; `check_rcs` accepts an E.164 phone number only and rejects
	// an email with a `400`, since RCS has no email addressing.
	Address string `json:"address" api:"required"`
	// Optional sender phone number. If omitted, an available phone from your pool is
	// used automatically.
	From param.Opt[string] `json:"from,omitzero"`
	paramObj
}

func (r HandleCheckParam) MarshalJSON() (data []byte, err error) {
	type shadow HandleCheckParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *HandleCheckParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type HandleCheckResponse struct {
	// The recipient address that was checked
	Address string `json:"address" api:"required"`
	// Whether the recipient supports the checked messaging service
	Available bool `json:"available" api:"required"`
	// Why `available` is `false`. Only present on a negative result.
	//
	// `not_supported` is the only value returned with a `200`, and it means the check
	// completed and the recipient is genuinely not reachable over this service. On
	// `check_rcs`, sender-side faults do not return `200` — they return `503` with a
	// specific error code. `check_imessage` does not use this mapping.
	//
	// Any of "not_supported".
	Reason HandleCheckResponseReason `json:"reason"`
	// The service that would actually carry a message to this address right now, which
	// is not always the service you checked — a recipient without RCS resolves to
	// `SMS`. Absent when the check could not determine one.
	SelectedService string `json:"selected_service"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Address         respjson.Field
		Available       respjson.Field
		Reason          respjson.Field
		SelectedService respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r HandleCheckResponse) RawJSON() string { return r.JSON.raw }
func (r *HandleCheckResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why `available` is `false`. Only present on a negative result.
//
// `not_supported` is the only value returned with a `200`, and it means the check
// completed and the recipient is genuinely not reachable over this service. On
// `check_rcs`, sender-side faults do not return `200` — they return `503` with a
// specific error code. `check_imessage` does not use this mapping.
type HandleCheckResponseReason string

const (
	HandleCheckResponseReasonNotSupported HandleCheckResponseReason = "not_supported"
)

type CapabilityCheckIMessageParams struct {
	HandleCheck HandleCheckParam
	paramObj
}

func (r CapabilityCheckIMessageParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.HandleCheck)
}
func (r *CapabilityCheckIMessageParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CapabilityCheckRCSParams struct {
	HandleCheck HandleCheckParam
	paramObj
}

func (r CapabilityCheckRCSParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.HandleCheck)
}
func (r *CapabilityCheckRCSParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
