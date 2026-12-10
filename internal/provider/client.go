package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const mediaType = "application/vnd.api+json"

var errNotFound = errors.New("not found")

// Client talks to the JSON:API module of Drupal core.
type Client struct {
	base     string
	username string
	password string
	http     *http.Client
}

func NewClient(base, username, password string) *Client {
	return &Client{
		base:     strings.TrimRight(base, "/"),
		username: username,
		password: password,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

type Role struct {
	UUID        string
	Name        string // machine name
	Label       string
	IsAdmin     bool
	Permissions []string
}

type User struct {
	UUID   string
	UID    int64
	Name   string
	Mail   string
	Status bool
	Roles  []string // machine names
}

type relationship struct {
	Data []resourceID `json:"data"`
}

type resourceID struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Meta *struct {
		TargetID string `json:"drupal_internal__target_id"`
	} `json:"meta,omitempty"`
}

type object struct {
	ID            string          `json:"id"`
	Attributes    json.RawMessage `json:"attributes"`
	Relationships struct {
		Roles relationship `json:"roles"`
	} `json:"relationships"`
}

type link struct {
	Href string `json:"href"`
}

func (c *Client) do(method, target string, body, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Accept", mediaType)
	if body != nil {
		req.Header.Set("Content-Type", mediaType)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s %s: %w. Is the jsonapi module enabled?", method, target, errNotFound)
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: HTTP %d: %s", method, target, resp.StatusCode, errorDetail(data))
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

func errorDetail(data []byte) string {
	var response struct {
		Message string `json:"message"`
		Errors  []struct {
			Title  string `json:"title"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	if json.Unmarshal(data, &response) == nil {
		var details []string
		for _, e := range response.Errors {
			details = append(details, strings.TrimSpace(e.Title+": "+e.Detail))
		}
		if len(details) > 0 {
			return strings.Join(details, "; ")
		}
		if response.Message != "" {
			return response.Message
		}
	}
	if len(data) > 300 {
		data = data[:300]
	}
	return string(data)
}

// list returns all objects of a collection, following the pagination links.
func (c *Client) list(path string) ([]object, error) {
	var all []object
	next := c.base + path
	for next != "" {
		var page struct {
			Data  []object `json:"data"`
			Links struct {
				Next *link `json:"next"`
			} `json:"links"`
			Meta struct {
				Omitted *json.RawMessage `json:"omitted"`
			} `json:"meta"`
		}
		if err := c.do(http.MethodGet, next, nil, &page); err != nil {
			return nil, err
		}
		if page.Meta.Omitted != nil {
			return nil, fmt.Errorf("Drupal hid records from user %q: it lacks the permission to view them", c.username)
		}
		all = append(all, page.Data...)
		next = ""
		if page.Links.Next != nil {
			// Keep the configured host, which may differ from the one Drupal
			// believes it has.
			u, err := url.Parse(page.Links.Next.Href)
			if err != nil {
				return nil, err
			}
			base, err := url.Parse(c.base)
			if err != nil {
				return nil, err
			}
			u.Scheme, u.Host = base.Scheme, base.Host
			next = u.String()
		}
	}
	return all, nil
}

func (c *Client) Roles() ([]Role, error) {
	objects, err := c.list("/jsonapi/user_role/user_role")
	if err != nil {
		return nil, err
	}
	roles := make([]Role, 0, len(objects))
	for _, o := range objects {
		var a struct {
			Name        string   `json:"drupal_internal__id"`
			Label       string   `json:"label"`
			IsAdmin     bool     `json:"is_admin"`
			Permissions []string `json:"permissions"`
		}
		if err := json.Unmarshal(o.Attributes, &a); err != nil {
			return nil, err
		}
		roles = append(roles, Role{UUID: o.ID, Name: a.Name, Label: a.Label, IsAdmin: a.IsAdmin, Permissions: a.Permissions})
	}
	return roles, nil
}

// Role returns the role with the given machine name.
func (c *Client) Role(name string) (Role, error) {
	roles, err := c.Roles()
	if err != nil {
		return Role{}, err
	}
	for _, r := range roles {
		if r.Name == name {
			return r, nil
		}
	}
	return Role{}, fmt.Errorf("role %q: %w", name, errNotFound)
}

func (c *Client) toUser(o object) (User, error) {
	var a struct {
		UID    int64   `json:"drupal_internal__uid"`
		Name   string  `json:"name"`
		Mail   *string `json:"mail"`
		Status bool    `json:"status"`
	}
	if err := json.Unmarshal(o.Attributes, &a); err != nil {
		return User{}, err
	}
	u := User{UUID: o.ID, UID: a.UID, Name: a.Name, Status: a.Status, Roles: []string{}}
	if a.Mail != nil {
		u.Mail = *a.Mail
	}
	var byUUID map[string]string
	for _, ref := range o.Relationships.Roles.Data {
		if ref.Meta != nil && ref.Meta.TargetID != "" {
			u.Roles = append(u.Roles, ref.Meta.TargetID)
			continue
		}
		if byUUID == nil {
			roles, err := c.Roles()
			if err != nil {
				return User{}, err
			}
			byUUID = map[string]string{}
			for _, r := range roles {
				byUUID[r.UUID] = r.Name
			}
		}
		u.Roles = append(u.Roles, byUUID[ref.ID])
	}
	return u, nil
}

func (c *Client) User(uuid string) (User, error) {
	var response struct {
		Data object `json:"data"`
	}
	if err := c.do(http.MethodGet, c.base+"/jsonapi/user/user/"+url.PathEscape(uuid), nil, &response); err != nil {
		return User{}, err
	}
	return c.toUser(response.Data)
}

func (c *Client) UserByName(name string) (User, error) {
	objects, err := c.list("/jsonapi/user/user?" + url.Values{"filter[name]": {name}}.Encode())
	if err != nil {
		return User{}, err
	}
	// The database may compare names case-insensitively.
	for _, o := range objects {
		u, err := c.toUser(o)
		if err != nil {
			return User{}, err
		}
		if u.Name == name {
			return u, nil
		}
	}
	return User{}, fmt.Errorf("user %q: %w", name, errNotFound)
}

// SaveUser creates a user if uuid is empty, and updates it otherwise. The roles
// given replace the roles of the user.
func (c *Client) SaveUser(uuid string, attributes map[string]any, roles []string) (User, error) {
	refs := []resourceID{}
	if len(roles) > 0 {
		existing, err := c.Roles()
		if err != nil {
			return User{}, err
		}
		byName := map[string]string{}
		for _, r := range existing {
			byName[r.Name] = r.UUID
		}
		for _, name := range roles {
			id, ok := byName[name]
			if !ok {
				return User{}, fmt.Errorf("role %q does not exist in Drupal", name)
			}
			refs = append(refs, resourceID{Type: "user_role--user_role", ID: id})
		}
	}
	data := map[string]any{
		"type":          "user--user",
		"attributes":    attributes,
		"relationships": map[string]any{"roles": map[string]any{"data": refs}},
	}
	method, target := http.MethodPost, c.base+"/jsonapi/user/user"
	if uuid != "" {
		method, target = http.MethodPatch, target+"/"+url.PathEscape(uuid)
		data["id"] = uuid
	}
	var response struct {
		Data object `json:"data"`
	}
	if err := c.do(method, target, map[string]any{"data": data}, &response); err != nil {
		return User{}, err
	}
	return c.toUser(response.Data)
}

func (c *Client) DeleteUser(uuid string) error {
	err := c.do(http.MethodDelete, c.base+"/jsonapi/user/user/"+url.PathEscape(uuid), nil, nil)
	if errors.Is(err, errNotFound) {
		return nil
	}
	return err
}
