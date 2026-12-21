package runtime

import "testing"

func TestEndpoint(t *testing.T) {
	for s, want := range map[string]bool{"postgres:5432": true, "": false, "bad": false, "host:0": false, "host:65536": false} {
		if valid(s) != want {
			t.Error(s)
		}
	}
}
