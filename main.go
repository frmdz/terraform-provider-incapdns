package main

import (
	"context"
	"log"

	"terraform-provider-incapdns/internal/provider"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// GoReleaser sets the version of a release
var version = "dev"

func main() {
	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/frmdz/incapdns",
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)
	if err != nil {
		log.Fatal(err.Error())
	}
}
