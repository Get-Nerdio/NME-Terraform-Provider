package main

//go:generate go run github.com/ogen-go/ogen/cmd/ogen@v1.20.3 --target internal/client/api --config internal/client/api_ogen_config.yaml --clean internal/client/api.json
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name nme

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/nerdio/terraform-provider-nme/internal/provider"
)

var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/nerdio/nme",
	})
	if err != nil {
		log.Fatal(err)
	}
}
