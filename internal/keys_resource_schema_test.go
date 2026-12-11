package statsig

import (
	"context"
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
