package provider

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PaloAltoNetworks/pango"
	"github.com/PaloAltoNetworks/pango/device/administrator"
	"github.com/PaloAltoNetworks/pango/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func administratorTestConfig(t *testing.T, fields map[string]attr.Value) tfsdk.Config {
	t.Helper()
	ctx := context.Background()
	schema := AdministratorResourceSchema()
	attrTypes := schema.Type().(types.ObjectType).AttrTypes
	values := make(map[string]attr.Value)
	for name, typ := range attrTypes {
		value, err := typ.ValueFromTerraform(ctx, tftypes.NewValue(typ.TerraformType(ctx), nil))
		if err != nil {
			t.Fatal(err)
		}
		values[name] = value
	}
	for name, value := range fields {
		values[name] = value
	}
	raw, err := types.ObjectValueMust(attrTypes, values).ToTerraformValue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return tfsdk.Config{Schema: schema, Raw: raw}
}

func TestAdministratorWriteOnlyValidation(t *testing.T) {
	for _, test := range []struct {
		name      string
		fields    map[string]attr.Value
		wantError bool
	}{
		{"paired", map[string]attr.Value{"password_wo": types.StringUnknown(), "password_wo_version": types.Int64Value(1)}, false},
		{"missing-version", map[string]attr.Value{"password_wo": types.StringValue("fixture")}, true},
		{"missing-password", map[string]attr.Value{"password_wo_version": types.Int64Value(1)}, true},
		{"zero-version", map[string]attr.Value{"password_wo": types.StringValue("fixture"), "password_wo_version": types.Int64Value(0)}, true},
		{"conflicting", map[string]attr.Value{"password": types.StringValue("legacy"), "password_wo": types.StringValue("fixture"), "password_wo_version": types.Int64Value(1)}, true},
		{"legacy", map[string]attr.Value{"password": types.StringValue("legacy")}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := &resource.ValidateConfigResponse{}
			r := &AdministratorResource{}
			r.ValidateConfigCustom(context.Background(), resource.ValidateConfigRequest{Config: administratorTestConfig(t, test.fields)}, resp)
			if resp.Diagnostics.HasError() != test.wantError {
				t.Fatal(resp.Diagnostics)
			}
		})
	}
}

func administratorTestClient(t *testing.T, handler http.HandlerFunc) *pango.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &pango.Client{Hostname: u.Host, Protocol: "http", ApiKey: "fixture", Transport: server.Client().Transport.(*http.Transport)}
	if err := client.Setup(); err != nil {
		t.Fatal(err)
	}
	return client
}

func TestAdministratorWriteOnlyCreateAndRotationUseConfig(t *testing.T) {
	password := "fixture<&password"
	calls := 0
	client := administratorTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		var cmd struct {
			Password string `xml:"password-hash>password"`
		}
		if err := xml.Unmarshal([]byte(r.Form.Get("cmd")), &cmd); err != nil {
			t.Error(err)
		}
		if cmd.Password != password {
			t.Error("hashing must use the apply config value, not the null plan")
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<response status="success"><result><phash>fixture-hash</phash></result></response>`))
	})
	r := &AdministratorResource{client: client}
	config := administratorTestConfig(t, map[string]attr.Value{"password_wo": types.StringValue(password), "password_wo_version": types.Int64Value(1)})
	model := AdministratorResourceModel{PasswordWo: types.StringNull(), PasswordWoVersion: types.Int64Value(1)}
	entry := &administrator.Entry{}
	createResp := &resource.CreateResponse{}
	r.PreCreate(context.Background(), resource.CreateRequest{Config: config}, createResp, &model, administrator.Location{}, entry, nil)
	if createResp.Diagnostics.HasError() {
		t.Fatal(createResp.Diagnostics)
	}
	if calls != 1 || entry.Phash == nil || *entry.Phash != "fixture-hash" {
		t.Fatal("create did not hash config password")
	}
	old := model
	old.PasswordWoVersion = types.Int64Value(0)
	updateResp := &resource.UpdateResponse{}
	r.PreUpdate(context.Background(), resource.UpdateRequest{Config: config}, updateResp, &model, &old, administrator.Location{}, entry, nil)
	if updateResp.Diagnostics.HasError() {
		t.Fatal(updateResp.Diagnostics)
	}
	if calls != 2 {
		t.Fatal("version change did not trigger rotation")
	}
}

func TestAdministratorWriteOnlyHashDiagnostic(t *testing.T) {
	const password = "sensitive-password-fixture"
	for _, test := range []struct {
		name     string
		response string
		detail   string
	}{
		{"API error", `<response status="error" code="13"><msg>` + password + `</msg></response>`, "API error code 13"},
		{"missing hash", `<response status="success"><result/></response>`, "empty administrator password hash"},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := administratorTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(test.response))
			})
			r := &AdministratorResource{client: client}
			config := administratorTestConfig(t, map[string]attr.Value{"password_wo": types.StringValue(password), "password_wo_version": types.Int64Value(1)})
			resp := &resource.CreateResponse{}
			entry := &administrator.Entry{}
			r.PreCreate(context.Background(), resource.CreateRequest{Config: config}, resp, nil, administrator.Location{}, entry, nil)
			if resp.Diagnostics.ErrorsCount() != 1 || entry.Phash != nil {
				t.Fatal("expected a hashing error without setting the hash")
			}
			detail := resp.Diagnostics.Errors()[0].Detail()
			if strings.Contains(detail, password) || !strings.Contains(detail, test.detail) {
				t.Fatal("expected a diagnostic that explains the failure without exposing the password")
			}
		})
	}
}

func TestAdministratorWriteOnlyUnchangedVersionDoesNotHash(t *testing.T) {
	model := AdministratorResourceModel{PasswordWoVersion: types.Int64Value(4)}
	hash := "UNCHANGED-HASH-FIXTURE"
	entry := &administrator.Entry{Phash: &hash}
	// A nil client/config is deliberate: an unnecessary hash call would panic.
	r := &AdministratorResource{}
	resp := &resource.UpdateResponse{}
	r.PreUpdate(context.Background(), resource.UpdateRequest{}, resp, &model, &model, administrator.Location{}, entry, nil)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if entry.Phash == nil || *entry.Phash != hash {
		t.Fatal("unexpected rotation")
	}
}

type administratorHashClient struct {
	util.PangoClient
	hash string
}

func (c administratorHashClient) RequestPasswordHash(context.Context, string) (string, error) {
	return c.hash, nil
}

func TestAdministratorWriteOnlyDoesNotPersistCredentials(t *testing.T) {
	ctx := context.Background()
	const hash = "SENSITIVE-HASH-FIXTURE"
	const plaintext = "SENSITIVE-PASSWORD-FIXTURE"
	for _, direction := range []string{"CopyToPango", "CopyFromPango"} {
		t.Run(direction, func(t *testing.T) {
			ev, err := NewEncryptedValuesManager(nil, false)
			if err != nil {
				t.Fatal(err)
			}
			legacy := AdministratorResourceModel{Name: types.StringValue("review"), Password: types.StringValue(plaintext)}
			var entry *administrator.Entry
			if d := legacy.CopyToPango(ctx, administratorHashClient{hash: hash}, nil, &entry, ev); d.HasError() {
				t.Fatal(d)
			}
			if value, ok := ev.GetPlaintextValue("/password"); !ok || value != plaintext {
				t.Fatal("legacy conversion did not store the plaintext fixture")
			}
			if value, ok := ev.GetEncryptedValue("/password"); !ok || value != hash {
				t.Fatal("legacy conversion did not store the hash fixture")
			}
			model := AdministratorResourceModel{
				Name:              legacy.Name,
				PasswordWoVersion: types.Int64Value(1),
			}
			switch direction {
			case "CopyToPango":
				if d := model.CopyToPango(ctx, nil, nil, &entry, ev); d.HasError() {
					t.Fatal(d)
				}
				if entry.Phash == nil || *entry.Phash != hash {
					t.Fatal("unrelated updates must preserve the server hash")
				}
			case "CopyFromPango":
				if d := model.CopyFromPango(ctx, nil, nil, entry, ev); d.HasError() {
					t.Fatal(d)
				}
				if !model.Password.IsNull() || !model.PasswordWo.IsNull() {
					t.Fatal("password must remain null in state")
				}
			}
			payload, err := json.Marshal(ev)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(payload), hash) || strings.Contains(string(payload), plaintext) {
				t.Fatal("credential retained in private state")
			}
		})
	}
}

func TestAdministratorDataSourceOmitsWriteOnlyPasswordFields(t *testing.T) {
	schema := AdministratorDataSourceSchema()
	for _, name := range []string{"password_wo", "password_wo_version"} {
		if _, ok := schema.Attributes[name]; ok {
			t.Errorf("unexpected data source attribute %q", name)
		}
	}
}
