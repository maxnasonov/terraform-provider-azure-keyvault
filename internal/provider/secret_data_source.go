// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"fmt"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &secretDataSource{}
	_ datasource.DataSourceWithConfigure = &secretDataSource{}
)

func NewSecretDataSource() datasource.DataSource {
	return &secretDataSource{}
}

type secretDataSource struct {
	cred *azidentity.DefaultAzureCredential
}

func (d *secretDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (d *secretDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"vault_name": schema.StringAttribute{
				Description: "Vault name for the Azure Key Vault.",
				Required:    true,
			},
			"secret_name": schema.StringAttribute{
				Description: "Secret name for the Azure Key Vault.",
				Required:    true,
			},
			"value": schema.StringAttribute{
				Description: "Secret value for the Azure Key Vault.",
				Computed:    true,
				Sensitive:   true,
			},
		},
	}
}

func (d *secretDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data secretDataSourceModel

	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	vaultUrl := fmt.Sprintf("https://%s.vault.azure.net/", data.VaultName)

	client, err := azsecrets.NewClient(vaultUrl, d.cred, nil)
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to create secrets client",
			err.Error(),
		)
		return
	}

	secretResponse, err := client.GetSecret(ctx, data.SecretName, "", nil)
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to get secret",
			err.Error(),
		)
		return
	}

	tflog.Info(ctx, "Successfully retrieved secret")
	data.Value = secretResponse.Value

	diags = resp.State.Set(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		log.Fatal("Failed to set state")
		return
	}
}

func (d *secretDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// Add a nil check when handling ProviderData because Terraform
	// sets that data after it calls the ConfigureProvider RPC.
	if req.ProviderData == nil {
		return
	}

	cred, ok := req.ProviderData.(*azidentity.DefaultAzureCredential)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *DataSourceData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.cred = cred
}

type secretDataSourceModel struct {
	VaultName  string  `tfsdk:"vault_name"`
	SecretName string  `tfsdk:"secret_name"`
	Value      *string `tfsdk:"value"`
}
