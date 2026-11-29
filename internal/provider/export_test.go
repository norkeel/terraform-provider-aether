package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// legacyProvider is this provider served under the type name it had as
// plane-shift/aether, so its resources are named aether_<x>. Tests use it to
// write state the way the old provider did and then move it.
type legacyProvider struct{ *norkeelProvider }

func (p legacyProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	p.norkeelProvider.Metadata(ctx, req, resp)
	resp.TypeName = legacyTypeName
}

// ClearProviderEnv blanks every variable Configure falls back to.
var ClearProviderEnv = clearProviderEnv

// NewLegacy builds legacyProvider for tests outside the package.
func NewLegacy(version string) func() provider.Provider {
	return func() provider.Provider { return legacyProvider{&norkeelProvider{version: version}} }
}
