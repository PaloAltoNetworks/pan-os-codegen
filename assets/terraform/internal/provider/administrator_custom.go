package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/PaloAltoNetworks/pango/device/administrator"
	panoserrors "github.com/PaloAltoNetworks/pango/errors"
	"github.com/PaloAltoNetworks/pango/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

type AdministratorCustom struct{}

func NewAdministratorCustom(_ *ProviderData) (*AdministratorCustom, error) {
	return &AdministratorCustom{}, nil
}

func (o *AdministratorResource) ValidateConfigCustom(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config AdministratorResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.PasswordWo.IsNull() && !config.Password.IsNull() {
		resp.Diagnostics.AddError("Conflicting passwords", "Configure either password or password_wo, not both.")
	}
	if config.PasswordWo.IsNull() != config.PasswordWoVersion.IsNull() {
		resp.Diagnostics.AddError("Incomplete write-only password", "password_wo and password_wo_version must be configured together.")
	}
	if !config.PasswordWoVersion.IsNull() && !config.PasswordWoVersion.IsUnknown() && config.PasswordWoVersion.ValueInt64() <= 0 {
		resp.Diagnostics.AddError("Invalid rotation version", "password_wo_version must be positive.")
	}
}

func (o *AdministratorResource) PreCreate(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse, _ *AdministratorResourceModel, _ administrator.Location, obj *administrator.Entry, _ *EncryptedValuesManager) {
	o.setWriteOnlyPassword(ctx, req.Config, &resp.Diagnostics, obj)
}

func (o *AdministratorResource) PreUpdate(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse, plan, state *AdministratorResourceModel, _ administrator.Location, obj *administrator.Entry, _ *EncryptedValuesManager) {
	if plan.PasswordWoVersion.IsNull() || plan.PasswordWoVersion.Equal(state.PasswordWoVersion) {
		return
	}
	o.setWriteOnlyPassword(ctx, req.Config, &resp.Diagnostics, obj)
}

func (o *AdministratorResource) setWriteOnlyPassword(ctx context.Context, cfg tfsdk.Config, diags *diag.Diagnostics, obj *administrator.Entry) {
	var config AdministratorResourceModel
	diags.Append(cfg.Get(ctx, &config)...)
	if diags.HasError() || config.PasswordWoVersion.IsNull() {
		return
	}
	if config.PasswordWo.IsUnknown() || config.PasswordWo.IsNull() || config.PasswordWo.ValueString() == "" {
		diags.AddError("Missing password", "password_wo must be a known non-empty value at apply time.")
		return
	}
	hash, err := o.client.RequestPasswordHash(ctx, config.PasswordWo.ValueString())
	if err != nil {
		// SDK errors can include the raw API response. Report only the safe error code.
		detail := "The administrator password hash request to PAN-OS failed."
		var apiErr panoserrors.Panos
		if errors.As(err, &apiErr) && apiErr.Code != 0 {
			detail = fmt.Sprintf("PAN-OS rejected the administrator password hash request (API error code %d).", apiErr.Code)
		}
		diags.AddError("Password hashing failed", detail)
		return
	}
	if hash == "" {
		diags.AddError("Password hashing failed", "PAN-OS returned an empty administrator password hash.")
		return
	}
	obj.Phash = &hash
}

func administratorCreatePasswordHash(ctx context.Context, client util.PangoClient, password string) (string, error) {
	return client.RequestPasswordHash(ctx, password)
}
