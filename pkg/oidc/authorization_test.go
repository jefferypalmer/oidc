//go:build go1.20

package oidc

import (
	"log/slog"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zitadel/schema"
)

func TestAuthRequest_LogValue(t *testing.T) {
	a := &AuthRequest{
		Scopes:       SpaceDelimitedArray{"a", "b"},
		ResponseType: "respType",
		ClientID:     "123",
		RedirectURI:  "http://example.com/callback",
	}
	want := slog.GroupValue(
		slog.Any("scopes", SpaceDelimitedArray{"a", "b"}),
		slog.String("response_type", "respType"),
		slog.String("client_id", "123"),
		slog.String("redirect_uri", "http://example.com/callback"),
	)
	got := a.LogValue()
	assert.Equal(t, want, got)
}

// TestAuthRequest_DecodeResource asserts that the gorilla-schema decoder
// populates AuthRequest.Resource from `resource` form values, including
// the RFC 8707 §2 case where the parameter appears more than once.
func TestAuthRequest_DecodeResource(t *testing.T) {
	tests := []struct {
		name   string
		values url.Values
		want   []string
	}{
		{
			name:   "absent",
			values: url.Values{"client_id": {"c"}},
			want:   nil,
		},
		{
			name:   "single",
			values: url.Values{"resource": {"https://api.example.com"}},
			want:   []string{"https://api.example.com"},
		},
		{
			name: "multiple",
			values: url.Values{
				"resource": {"https://api.example.com", "https://mcp.example.com"},
			},
			want: []string{"https://api.example.com", "https://mcp.example.com"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dec := schema.NewDecoder()
			dec.IgnoreUnknownKeys(true)
			var got AuthRequest
			require := assert.New(t)
			require.NoError(dec.Decode(&got, tt.values))
			assert.Equal(t, tt.want, got.Resource)
		})
	}
}
