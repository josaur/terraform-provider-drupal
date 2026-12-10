package provider

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.ResourceWithConfigure   = &userResource{}
	_ resource.ResourceWithImportState = &userResource{}
)

type userResource struct {
	client *Client
}

type userModel struct {
	ID       types.String `tfsdk:"id"`
	UID      types.Int64  `tfsdk:"uid"`
	Name     types.String `tfsdk:"name"`
	Mail     types.String `tfsdk:"mail"`
	Password types.String `tfsdk:"password"`
	Status   types.Bool   `tfsdk:"status"`
	Roles    types.Set    `tfsdk:"roles"`
}

func newUserResource() resource.Resource { return &userResource{} }

func (r *userResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *userResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Drupal user account, for example a service account. Destroying the resource cancels the account the way the site is configured to: by default Drupal blocks it and keeps it, and the provider warns about that.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "UUID of the user.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"uid": schema.Int64Attribute{
				Computed:      true,
				Description:   "Numeric user ID.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true, Description: "User name."},
			"mail": schema.StringAttribute{Required: true, Description: "E-mail address. Drupal requires it to be unique."},
			"password": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Password. It is stored in the Terraform state and never read back, so changes made in Drupal are not detected. Leave it out for accounts that only use API keys.",
			},
			"status": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the account is active. Defaults to true.",
			},
			"roles": schema.SetAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
				Description: "Machine names of the roles of the user. The list is authoritative. The roles must already exist. Do not list `authenticated`.",
			},
		},
	}
}

func (r *userResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client, _ = req.ProviderData.(*Client)
}

func (r *userResource) save(ctx context.Context, uuid string, plan *userModel, prior *userModel, diags *diag.Diagnostics) {
	attributes := map[string]any{
		"name":   plan.Name.ValueString(),
		"mail":   plan.Mail.ValueString(),
		"status": plan.Status.ValueBool(),
	}
	if !plan.Password.IsNull() && (prior == nil || !plan.Password.Equal(prior.Password)) {
		attributes["pass"] = plan.Password.ValueString()
	}
	roles := []string{}
	diags.Append(plan.Roles.ElementsAs(ctx, &roles, false)...)
	if diags.HasError() {
		return
	}
	user, err := r.client.SaveUser(uuid, attributes, roles)
	if err != nil {
		diags.AddError("Error saving user", err.Error())
		return
	}
	diags.Append(plan.set(ctx, user)...)
}

// set copies what Drupal knows about the user into the model. The password is
// kept as it is.
func (m *userModel) set(ctx context.Context, u User) diag.Diagnostics {
	m.ID = types.StringValue(u.UUID)
	m.UID = types.Int64Value(u.UID)
	m.Name = types.StringValue(u.Name)
	m.Mail = types.StringValue(u.Mail)
	m.Status = types.BoolValue(u.Status)
	roles, diags := types.SetValueFrom(ctx, types.StringType, u.Roles)
	m.Roles = roles
	return diags
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, "", &plan, nil, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	}
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	user, err := r.client.User(state.ID.ValueString())
	if errors.Is(err, errNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading user", err.Error())
		return
	}
	resp.Diagnostics.Append(state.set(ctx, user)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state userModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.save(ctx, state.ID.ValueString(), &plan, &state, &resp.Diagnostics)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	}
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteUser(state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting user", err.Error())
		return
	}
	// Drupal answers with success even if it only blocked the account.
	user, err := r.client.User(state.ID.ValueString())
	switch {
	case errors.Is(err, errNotFound):
	case err != nil:
		resp.Diagnostics.AddError("Error checking the deleted user", err.Error())
	case user.Status:
		resp.Diagnostics.AddError("User was not deleted",
			fmt.Sprintf("The account %q still exists and is active.", user.Name))
	default:
		resp.Diagnostics.AddWarning("User was blocked, not deleted",
			fmt.Sprintf("Drupal keeps the account %q because of its account cancellation method (Configuration > People > Account settings). "+
				"The name stays taken: import the account to manage it again.", user.Name))
	}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ImportState accepts a UUID or a user name.
func (r *userResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := req.ID
	if !uuidPattern.MatchString(id) {
		user, err := r.client.UserByName(id)
		if err != nil {
			resp.Diagnostics.AddError("Error importing user", err.Error())
			return
		}
		id = user.UUID
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
