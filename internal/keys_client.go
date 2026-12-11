package statsig

import (
	"context"
	"errors"
	"strings"

	"github.com/statsig-io/terraform-provider-statsig/internal/resource_keys"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type keysClient struct {
	endpoint  string
	transport *Transport
}

func newKeysClient(transport *Transport) *keysClient {
	return &keysClient{
		endpoint:  "keys",
		transport: transport,
	}
}

func (c *keysClient) read(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	return runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		id := key.Key.ValueString()
		res, err := c.transport.GetItem(c.endpoint, id, &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, redactKey(err, id)
	})
}

func (c *keysClient) create(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	return runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		res, err := c.transport.Post(c.endpoint, resource_keys.KeyToAPIInputModel(ctx, key), &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, err
	})
}

func (c *keysClient) update(ctx context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	return runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		id := key.Key.ValueString()
		res, err := c.transport.Patch(c.endpoint, id, resource_keys.KeyToAPIInputModel(ctx, key), &data)
		resource_keys.KeyFromAPIInputModel(ctx, diags, key, data)
		return res, redactKey(err, id)
	})
}

func (c *keysClient) delete(_ context.Context, key *resource_keys.KeysModel) diag.Diagnostics {
	if key.Key.IsUnknown() {
		key.Key = types.StringNull()
	}

	return runWithDiagnostics(func(diags diag.Diagnostics) (*APIResponse, error) {
		var data resource_keys.KeysAPIOutputModel
		id := key.Key.ValueString()
		res, err := c.transport.Delete(c.endpoint, id, &data)
		return res, redactKey(err, id)
	})
}

// redactKey strips the key from transport errors. The key is the item URL's
// last segment, and transport errors on a bad status or a failed connection
// include the full URL.
func redactKey(err error, key string) error {
	if err == nil || key == "" {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), key, "<redacted>"))
}
