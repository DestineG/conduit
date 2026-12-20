package access

import (
	"testing"
)

func TestClientVersionGate(t *testing.T) {
	for client, want := range map[string]bool{"3.7.0": false, "conduit-mobile/3.6.999": false, "conduit-mobile/3.7.0": true, "conduit-mobile/3.7.0-beta": false, "conduit-mobile/3.7.0+36": true, "conduit-mobile/4.0.0-alpha.1": true, "conduit-mobile/4.0.0-01": false, "conduit-mobile/4.0.0+bad..build": false} {
		if supportedClient(client) != want {
			t.Error(client)
		}
	}
}
