package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestPublishedNetflowResourceRemainsRegistered(t *testing.T) {
	p := NewV2("test")()
	ctx := context.Background()
	for _, factory := range p.Resources(ctx) {
		var metadata resource.MetadataResponse
		factory().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "unifi"}, &metadata)
		if metadata.TypeName == "unifi_setting_netflow" {
			return
		}
	}
	t.Fatal("published unifi_setting_netflow resource is missing")
}
