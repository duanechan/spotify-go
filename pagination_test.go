package spotify

import "testing"

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		opts PageOptions
		want string
	}{
		{
			name: "empty",
			opts: PageOptions{},
			want: "",
		},
		{
			name: "limit only",
			opts: PageOptions{Limit: 1},
			want: "?limit=1",
		},
		{
			name: "offset only",
			opts: PageOptions{Offset: 5},
			want: "?offset=5",
		},
		{
			name: "both",
			opts: PageOptions{Limit: 6, Offset: 7},
			want: "?limit=6&offset=7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.opts.encode()
			if got != tt.want {
				t.Errorf("encode() = %s, want %s", got, tt.want)
			}
		})
	}
}
