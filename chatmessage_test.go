// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package linqgo_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/linq-team/linq-go"
	"github.com/linq-team/linq-go/internal/testutil"
	"github.com/linq-team/linq-go/option"
	"github.com/linq-team/linq-go/shared"
)

func TestChatMessageListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := linqgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Chats.Messages.List(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		linqgo.ChatMessageListParams{
			Cursor: linqgo.String("cursor"),
			Limit:  linqgo.Int(1),
		},
	)
	if err != nil {
		var apierr *linqgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestChatMessageSendWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := linqgo.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Chats.Messages.Send(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		linqgo.ChatMessageSendParams{
			Message: linqgo.MessageContentParam{
				Effect: linqgo.MessageEffectParam{
					Name: linqgo.String("confetti"),
					Type: linqgo.MessageEffectTypeScreen,
				},
				Experience: linqgo.MessageContentExperienceParam{
					Action: "attach_card",
					Name:   "agentcard",
					Params: map[string]any{
						"foo": "bar",
					},
				},
				IdempotencyKey: linqgo.String("msg-abc123xyz"),
				Parts: []linqgo.MessageContentPartUnionParam{{
					OfText: &linqgo.TextPartParam{
						Type:  linqgo.TextPartTypeText,
						Value: "Hello, world!",
						InlineStickers: []linqgo.InlineStickerParam{{
							Range:        []int64{15, 17},
							AttachmentID: linqgo.String("550e8400-e29b-41d4-a716-446655440000"),
							URL:          linqgo.String("https://cdn.linqapp.com/attachments/partners/acme/550e8400-e29b-41d4-a716-446655440000/sticker.png"),
						}, {
							Range:        []int64{19, 21},
							AttachmentID: linqgo.String("7c9e6679-7425-40de-944b-e07fc1f90ae7"),
							URL:          linqgo.String("https://cdn.linqapp.com/attachments/partners/acme/550e8400-e29b-41d4-a716-446655440000/sticker.png"),
						}},
						Mention:      linqgo.String("+14155551234"),
						MentionRange: []int64{4, 9},
						TextDecorations: []shared.TextDecorationParam{{
							Range:     []int64{0, 5},
							Animation: shared.TextDecorationAnimationShake,
							Style:     shared.TextDecorationStyleBold,
						}, {
							Range:     []int64{6, 11},
							Animation: shared.TextDecorationAnimationShake,
							Style:     shared.TextDecorationStyleBold,
						}},
					},
				}},
				PreferredService: shared.ServiceTypeIMessage,
				ReplyTo: linqgo.ReplyToParam{
					MessageID: "550e8400-e29b-41d4-a716-446655440000",
					PartIndex: linqgo.Int(0),
				},
				Subject: linqgo.String("Your order has shipped"),
			},
			ForceNotify:    linqgo.Bool(false),
			OverrideOptout: linqgo.Bool(false),
		},
	)
	if err != nil {
		var apierr *linqgo.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
