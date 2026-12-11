package statsig

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

func TestKeysResourceKeyIsSensitive(t *testing.T) {
	resp := &resource.SchemaResponse{}
	NewKeysResource().Schema(context.Background(), resource.SchemaRequest{}, resp)
	if !resp.Schema.Attributes["key"].(schema.StringAttribute).Sensitive {
		t.Fatal("statsig_keys.key must be Sensitive")
	}
}

func TestRedactKey(t *testing.T) {
	err := redactKey(errors.New("failed GET request to https://api.statsig.com/console/v1/keys/secret-abc with status code 500"), "secret-abc")
	if strings.Contains(err.Error(), "secret-abc") {
		t.Fatalf("key not redacted: %s", err)
	}
	if redactKey(nil, "secret-abc") != nil {
		t.Fatal("nil error must stay nil")
	}
}
