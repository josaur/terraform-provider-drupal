package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// role

type roleDataSource struct{ client *Client }

func newRoleDataSource() datasource.DataSource { return &roleDataSource{} }

func (d *roleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func roleAttributes(name schema.StringAttribute) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, Description: "Same as `name`."},
		"name":        name,
		"label":       schema.StringAttribute{Computed: true, Description: "Label of the role."},
		"is_admin":    schema.BoolAttribute{Computed: true, Description: "Whether the role has all permissions."},
		"permissions": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Permissions of the role."},
	}
}

func (d *roleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a Drupal role by its machine name.",
		Attributes:  roleAttributes(schema.StringAttribute{Required: true, Description: "Machine name of the role."}),
	}
}

func (d *roleDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	d.client, _ = req.ProviderData.(*Client)
}

func (d *roleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	role, err := d.client.Role(name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading role", err.Error())
		return
	}
	var model roleModel
	resp.Diagnostics.Append(model.set(ctx, role)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, model)...)
}

// roles

type rolesDataSource struct{ client *Client }

func newRolesDataSource() datasource.DataSource { return &rolesDataSource{} }

func (d *rolesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_roles"
}

func (d *rolesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all Drupal roles.",
		Attributes: map[string]schema.Attribute{
			"roles": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "All roles.",
				NestedObject: schema.NestedAttributeObject{Attributes: roleAttributes(schema.StringAttribute{Computed: true, Description: "Machine name of the role."})},
			},
		},
	}
}

func (d *rolesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	d.client, _ = req.ProviderData.(*Client)
}

func (d *rolesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	roles, err := d.client.Roles()
	if err != nil {
		resp.Diagnostics.AddError("Error reading roles", err.Error())
		return
	}
	models := make([]roleModel, len(roles))
	for i, role := range roles {
		resp.Diagnostics.Append(models[i].set(ctx, role)...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("roles"), models)...)
}

// user

type userDataSource struct{ client *Client }

type userDataModel struct {
	ID     types.String `tfsdk:"id"`
	UID    types.Int64  `tfsdk:"uid"`
	Name   types.String `tfsdk:"name"`
	Mail   types.String `tfsdk:"mail"`
	Status types.Bool   `tfsdk:"status"`
	Roles  types.Set    `tfsdk:"roles"`
}

func newUserDataSource() datasource.DataSource { return &userDataSource{} }

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a Drupal user by name.",
		Attributes: map[string]schema.Attribute{
			"name":   schema.StringAttribute{Required: true, Description: "User name."},
			"id":     schema.StringAttribute{Computed: true, Description: "UUID of the user."},
			"uid":    schema.Int64Attribute{Computed: true, Description: "Numeric user ID."},
			"mail":   schema.StringAttribute{Computed: true, Description: "E-mail address."},
			"status": schema.BoolAttribute{Computed: true, Description: "Whether the account is active."},
			"roles":  schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Machine names of the roles."},
		},
	}
}

func (d *userDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	d.client, _ = req.ProviderData.(*Client)
}

func (d *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}
	user, err := d.client.UserByName(name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading user", err.Error())
		return
	}
	var model userModel
	resp.Diagnostics.Append(model.set(ctx, user)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, userDataModel{
		ID: model.ID, UID: model.UID, Name: model.Name, Mail: model.Mail, Status: model.Status, Roles: model.Roles,
	})...)
}
