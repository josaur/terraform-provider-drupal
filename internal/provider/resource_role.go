package provider

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure   = &roleResource{}
	_ resource.ResourceWithImportState = &roleResource{}
	_ resource.ResourceWithModifyPlan  = &roleResource{}
)

type roleResource struct {
	client *Client
}

type roleModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Label       types.String `tfsdk:"label"`
	IsAdmin     types.Bool   `tfsdk:"is_admin"`
	Permissions types.Set    `tfsdk:"permissions"`
}

const readOnlyRole = "Drupal has no API to create, change or delete roles."

func newRoleResource() resource.Resource { return &roleResource{} }

func (r *roleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (r *roleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Tracks an existing Drupal role. It can only be imported: " + readOnlyRole +
			" Set `permissions` to make Terraform fail when the role in Drupal differs from what you expect. Destroying the resource only removes it from the state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Same as `name`.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true, Description: "Machine name of the role."},
			"label": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Description:   "Label of the role. If set, it must match Drupal.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"is_admin": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the role has all permissions.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"permissions": schema.SetAttribute{
				ElementType:   types.StringType,
				Optional:      true,
				Computed:      true,
				Description:   "Permissions of the role. If set, they must match Drupal exactly.",
				PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *roleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client, _ = req.ProviderData.(*Client)
}

// ModifyPlan reports at plan time what applying could not do.
func (r *roleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		resp.Diagnostics.AddWarning("Role is not deleted",
			readOnlyRole+" The role is only removed from the Terraform state.")
		return
	}
	var config roleModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if req.State.Raw.IsNull() {
		resp.Diagnostics.AddError("Roles cannot be created",
			fmt.Sprintf("%s Create the role %s in Drupal and import it:\n\nimport {\n  to = drupal_role.<label>\n  id = %s\n}",
				readOnlyRole, config.Name, config.Name))
		return
	}
	var state roleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(differences(ctx, config, state)...)
}

// differences returns an error for each configured value that Drupal does not
// have.
func differences(ctx context.Context, config, actual roleModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if !config.Name.IsUnknown() && !config.Name.Equal(actual.Name) {
		diags.AddAttributeError(path.Root("name"), "Role cannot be renamed",
			readOnlyRole+" To track another role, remove this resource from the state and import the other one.")
	}
	if !config.Label.IsNull() && !config.Label.IsUnknown() && !config.Label.Equal(actual.Label) {
		diags.AddAttributeError(path.Root("label"), "Role label differs",
			fmt.Sprintf("Drupal has %s, the configuration says %s. %s", actual.Label, config.Label, readOnlyRole))
	}
	if config.Permissions.IsNull() || config.Permissions.IsUnknown() {
		return diags
	}
	var wanted []types.String
	diags.Append(config.Permissions.ElementsAs(ctx, &wanted, false)...)
	var have []string
	diags.Append(actual.Permissions.ElementsAs(ctx, &have, false)...)
	var missing, extra, known []string
	complete := true
	for _, w := range wanted {
		if w.IsUnknown() {
			complete = false
			continue
		}
		known = append(known, w.ValueString())
		if !slices.Contains(have, w.ValueString()) {
			missing = append(missing, w.ValueString())
		}
	}
	for _, h := range have {
		if complete && !slices.Contains(known, h) {
			extra = append(extra, h)
		}
	}
	if len(missing)+len(extra) == 0 {
		return diags
	}
	slices.Sort(missing)
	slices.Sort(extra)
	var detail strings.Builder
	fmt.Fprintf(&detail, "%s Change the role %s in Drupal, or adjust the configuration.\n", readOnlyRole, actual.Name)
	if len(missing) > 0 {
		fmt.Fprintf(&detail, "\nMissing in Drupal: %s", strings.Join(missing, ", "))
	}
	if len(extra) > 0 {
		fmt.Fprintf(&detail, "\nOnly in Drupal: %s", strings.Join(extra, ", "))
	}
	diags.AddAttributeError(path.Root("permissions"), "Role permissions differ", detail.String())
	return diags
}

func (m *roleModel) set(ctx context.Context, role Role) diag.Diagnostics {
	m.ID = types.StringValue(role.Name)
	m.Name = types.StringValue(role.Name)
	m.Label = types.StringValue(role.Label)
	m.IsAdmin = types.BoolValue(role.IsAdmin)
	permissions := role.Permissions
	if permissions == nil {
		permissions = []string{}
	}
	set, diags := types.SetValueFrom(ctx, types.StringType, permissions)
	m.Permissions = set
	return diags
}

func (r *roleResource) Create(_ context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddError("Roles cannot be created", readOnlyRole+" Import the role instead.")
}

func (r *roleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state roleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	role, err := r.client.Role(state.ID.ValueString())
	if errors.Is(err, errNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading role", err.Error())
		return
	}
	resp.Diagnostics.Append(state.set(ctx, role)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update is only reached when nothing has to change in Drupal, or when a value
// was unknown while planning.
func (r *roleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state roleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(differences(ctx, plan, state)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	}
}

func (r *roleResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

func (r *roleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
