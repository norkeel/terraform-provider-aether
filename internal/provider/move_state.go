package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Before it moved to norkeel/norkeel this provider was published as
// plane-shift/aether, with resources named aether_<x>.
const (
	legacyTypeName = "aether"
	legacySource   = "plane-shift/" + legacyTypeName
)

// movedFromAether lets a `moved` block take a resource from its
// plane-shift/aether name (aether_<x>) to norkeel_<x> without recreating it
// (Terraform 1.8+, and OpenTofu versions that support moves between resource
// types). The move renamed types and nothing else, so the source state is
// decoded with the resource's own schema and kept as is.
func movedFromAether(ctx context.Context, r resource.Resource) []resource.StateMover {
	var meta resource.MetadataResponse
	r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: legacyTypeName}, &meta)
	return []resource.StateMover{{StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
		// Anything else is not ours to move: leaving the response empty makes
		// the framework report that no mover matched. The host is not
		// compared, so the Terraform Registry, the OpenTofu Registry and
		// mirrors all match.
		if req.SourceTypeName != meta.TypeName || !strings.HasSuffix(req.SourceProviderAddress, "/"+legacySource) {
			return
		}
		target := resp.TargetState.Schema
		if req.SourceSchemaVersion != target.GetVersion() {
			resp.Diagnostics.AddError("Cannot move "+req.SourceTypeName,
				fmt.Sprintf("The state of %s has schema version %d; this provider moves version %d only, so a `moved` block cannot take it. Remove it from the state and import it under its new name instead.",
					req.SourceTypeName, req.SourceSchemaVersion, target.GetVersion()))
			return
		}
		v, err := req.SourceRawState.Unmarshal(target.Type().TerraformType(ctx))
		if err != nil {
			resp.Diagnostics.AddError("Cannot move "+req.SourceTypeName,
				fmt.Sprintf("The state of %s from %s does not match this provider's schema for it: %s", req.SourceTypeName, req.SourceProviderAddress, err))
			return
		}
		resp.TargetState.Raw = v
		resp.TargetPrivate = req.SourcePrivate
	}}}
}
