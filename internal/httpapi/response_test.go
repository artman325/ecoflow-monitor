package httpapi

import (
	"encoding/json"
	"testing"
)

func TestResponse(t *testing.T) {
	rec := `{"time":"2026-12-03T15:14:18+02:00","online":true,"data":{"pd.wattsOutSum":148,"pd.remainTime":580}}`
	recInvalid := `{"time":"2026-12-03T15:14:18+02:00","online":true,"data":{"pd.wattsO` // cut off
	tests := []struct {
		name         string
		want         string
		wantBuildErr bool
		call         func() ([]byte, error)
	}{
		{
			name:         "loading",
			want:         `{"ok":false,"error":{"category":"loading","text":"waiting for the first poll"}}`,
			wantBuildErr: false,
			call: func() ([]byte, error) {
				return BuildLoading(), nil
			},
		},
		{
			name:         "poll-failed",
			want:         `{"ok":false,"error":{"category":"errorCategory","text":"errorText"}}`,
			wantBuildErr: false,
			call: func() ([]byte, error) {
				return BuildError("errorCategory", "errorText", nil)
			},
		},
		{
			name:         "poll-failed-with-record",
			want:         `{"ok":false,"record":{"time":"2026-12-03T15:14:18+02:00","online":true,"data":{"pd.wattsOutSum":148,"pd.remainTime":580}},"error":{"category":"errorCategory","text":"errorText"}}`,
			wantBuildErr: false,
			call: func() ([]byte, error) {
				return BuildError("errorCategory", "errorText", json.RawMessage(rec))
			},
		},
		{
			name:         "poll-ok",
			want:         `{"ok":true,"record":{"time":"2026-12-03T15:14:18+02:00","online":true,"data":{"pd.wattsOutSum":148,"pd.remainTime":580}}}`,
			wantBuildErr: false,
			call: func() ([]byte, error) {
				return BuildRecord(json.RawMessage(rec))
			},
		},
		{
			name:         "poll-failed-invalid-record",
			wantBuildErr: true,
			call: func() ([]byte, error) {
				return BuildError("errorCategory", "errorText", json.RawMessage(recInvalid))
			},
		},
		{
			name:         "poll-ok-invalid-record",
			wantBuildErr: true,
			call: func() ([]byte, error) {
				return BuildRecord(json.RawMessage(recInvalid))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.call()

			if tc.wantBuildErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(got) != tc.want {
				t.Fatalf("got %s, want %s", string(got), tc.want)
			}
		})
	}
}
