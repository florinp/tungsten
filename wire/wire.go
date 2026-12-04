// Package wire holds the JSON shapes the panel sends to the browser (ADR-001).
//
// These types are the source of truth for @tungsten-admin/core's TypeScript
// types: internal/cmd/tsgen writes them from this package's source into the
// core package's src/wire.gen.ts, which lives in the tungsten-core
// repository (its scripts/sync-go.sh runs tsgen).
package wire

import "github.com/florinp/tungsten/cond"

// Protocol is the wire protocol version. It increases only on a breaking
// change: a removed field, a changed meaning or a renamed type.
const Protocol = 1

// Node is one component in a page's tree: a field, layout, column or action.
// Props holds the per-type props struct named by Type.
type Node struct {
	// ID is stable within the page, such as "form.title" or
	// "table.main.record.delete".
	ID string `json:"id"`
	// Type names the renderer, such as "field.text-input" or "layout.section".
	Type string `json:"type"`
	// Component is the registry key of a custom node.
	Component string `json:"component,omitzero"`
	// Path is a field's state path, such as "title", with "*" for each
	// repeater item it sits in, such as "items.*.name".
	Path     string            `json:"path,omitzero"`
	Props    any               `json:"props"`
	Children []Node            `json:"children,omitzero"`
	Slots    map[string][]Node `json:"slots,omitzero"`
	// Visible is the condition under which the component shows; it shows
	// always when nil (ADR-002).
	Visible *cond.Condition `json:"visible,omitzero"`
	// Disabled is the condition under which the component and everything in
	// it is disabled. An "and" with no operands is always true.
	Disabled *cond.Condition `json:"disabled,omitzero"`
	// Required is the condition under which a field is required, beyond a
	// required field's props.
	Required *cond.Condition `json:"required,omitzero"`
	// Live makes changes to the field ask the server to re-evaluate the form
	// through /-/eval.
	Live *Live `json:"live,omitzero"`
	// Span is how much of its parent's grid the component takes.
	Span *Span `json:"span,omitzero"`
	// Hidden marks a placeholder for a component the server hides. An eval
	// response may replace it with the component when it shows again.
	Hidden bool `json:"hidden,omitzero"`
	// Scope is set on an eval patch for a node inside a repeater item: the
	// item's concrete path, such as "addresses.1". The patch replaces the
	// node in that item only; nodes keep their template IDs in every item.
	Scope string `json:"scope,omitzero"`
}

// Live says when a field's changes are sent to /-/eval.
type Live struct {
	// On is "change", "blur" or "debounce".
	On LiveOn `json:"on"`
	// Debounce is the pause, in milliseconds, after the last change.
	Debounce int `json:"debounce,omitzero"`
}

// LiveOn is when a live field triggers evaluation.
type LiveOn string

const (
	LiveOnChange   LiveOn = "change"
	LiveOnBlur     LiveOn = "blur"
	LiveOnDebounce LiveOn = "debounce"
)

// Grid is a number of grid columns per breakpoint. Zero means "inherit the
// next smaller breakpoint".
type Grid struct {
	Default int `json:"default,omitzero"`
	SM      int `json:"sm,omitzero"`
	MD      int `json:"md,omitzero"`
	LG      int `json:"lg,omitzero"`
	XL      int `json:"xl,omitzero"`
	XXL     int `json:"2xl,omitzero"`
}

// Span places a component in its parent's grid.
type Span struct {
	// Full spans every column.
	Full bool `json:"full,omitzero"`
	// Cols is the number of columns spanned per breakpoint.
	Cols Grid `json:"cols,omitzero"`
	// Start is the column the component starts at per breakpoint.
	Start Grid `json:"start,omitzero"`
}

// Page is the structure of one panel page. Its data travels separately in
// the data.* props.
type Page struct {
	// Kind is the page kind: "resource.list", "resource.create",
	// "resource.edit", "resource.view", "dashboard", "custom", "error", or
	// an auth page:
	// "auth.login", "auth.password-request", "auth.password-reset" or
	// "auth.profile"; or, in a panel with tenancy, "tenant.register" or
	// "tenant.profile". Auth pages other than the profile, and the tenant
	// register page, render without the panel's sidebar.
	Kind  string `json:"kind"`
	Title string `json:"title"`
	// Subheading is a line of text under the title.
	Subheading  string  `json:"subheading,omitzero"`
	Breadcrumbs []Crumb `json:"breadcrumbs"`
	// Actions are the page's header actions.
	Actions []Node `json:"actions"`
	Body    []Node `json:"body"`
	// Route is the name of the route the page was rendered for.
	Route string `json:"route"`
	// RecordKey is the key of the page's record on edit and view pages.
	RecordKey string `json:"recordKey,omitzero"`
	// Operation is the schema operation: "create", "edit" or "view".
	Operation string `json:"operation,omitzero"`
	// Signature binds endpoint calls made from this page to it.
	Signature string `json:"signature"`
	// Relations are the relation managers shown under the form or the
	// infolist.
	Relations []RelationTab `json:"relations,omitzero"`
	// Header and Footer hold the widgets shown above and below the body of
	// a resource page: each is a "widgets" node, or empty.
	Header []Node `json:"header,omitzero"`
	Footer []Node `json:"footer,omitzero"`
}

// RelationTab is a relation manager on a record page: a table of the
// records of one of the record's relationships, shown in a tab under the
// form. Its rows are in the deferred data.tables.<TableID> prop.
type RelationTab struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Table Node   `json:"table"`
}

// Crumb is one breadcrumb. The last crumb has no URL.
type Crumb struct {
	Label string `json:"label"`
	URL   string `json:"url,omitzero"`
}

// Shared is the shell state shared with every panel page as the "tungsten"
// prop.
type Shared struct {
	Protocol   int        `json:"protocol"`
	Version    string     `json:"version"`
	Panel      Panel      `json:"panel"`
	Navigation []NavGroup `json:"navigation"`
	// UserMenu lists the entries of the user menu, after the profile link
	// and before the logout button.
	UserMenu []MenuItem `json:"userMenu"`
	User     *User      `json:"user"`
	// Auth holds the URLs of the panel's auth pages; a page the panel does
	// not have is empty.
	Auth   AuthLinks `json:"auth"`
	Locale Locale    `json:"locale"`
	Theme  Theme     `json:"theme"`
	// Messages are the framework's and the plugins' strings in the page's
	// locale, by key, for the browser's own text (ADR-012).
	Messages map[string]string `json:"messages"`
	// Badges are the navigation badges by item ID. They load after the page
	// as the deferred group "badges", so they are absent at first.
	Badges map[string]Badge `json:"badges,omitzero"`
	// Hooks are the render hooks' nodes for this page, by slot name, such
	// as "sidebar.footer" (hook.Name). Slots with nothing are left out.
	Hooks map[string][]Node `json:"hooks,omitzero"`
	// Notifications is set when the panel has database notifications. The
	// unread count travels as its own prop, tungsten.unread.
	Notifications *NotificationsConfig `json:"notifications,omitzero"`
	// Unread is the number of unread database notifications.
	Unread int `json:"unread,omitzero"`
	// Tenant is set in a panel with tenancy, on pages inside a tenant.
	Tenant *TenantShared `json:"tenant,omitzero"`
	// Search is set when the panel has global search, which renders with
	// the global-search item.
	Search *SearchConfig `json:"search,omitzero"`
}

// SearchConfig configures the shell's global search.
type SearchConfig struct {
	// URL is the search endpoint, /{panel}/-/search, asked with ?q=.
	URL string `json:"url"`
	// Keys are the keyboard shortcuts that open the search, such as
	// "mod+k", where mod is Cmd on a Mac and Ctrl elsewhere.
	Keys []string `json:"keys"`
}

// SearchResults is the answer of the global search endpoint: the matching
// records, grouped by resource, in the panel's navigation order.
type SearchResults struct {
	Groups []SearchGroup `json:"groups"`
}

// SearchGroup is one resource's matching records.
type SearchGroup struct {
	// Resource is the resource's slug.
	Resource string         `json:"resource"`
	Label    string         `json:"label"`
	Results  []SearchResult `json:"results"`
}

// SearchResult is one matching record.
type SearchResult struct {
	Title   string         `json:"title"`
	Details []SearchDetail `json:"details,omitzero"`
	URL     string         `json:"url"`
}

// SearchDetail is a labelled value shown under a result's title.
type SearchDetail struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ReorderRequest is the body of POST /{panel}/-/reorder: the keys of the
// rows of a reorderable table, in their new order. Query is the table's
// query string, which names its tab.
type ReorderRequest struct {
	PageRef `json:",inline"`
	Table   string   `json:"table"`
	Query   string   `json:"query"`
	Keys    []string `json:"keys"`
}

// TenantShared is the tenant a page is in, and the tenant switcher.
type TenantShared struct {
	Current TenantOption `json:"current"`
	// Switcher lists the user's tenants, the current one included. Each
	// URL is the tenant's dashboard; it is absolute in domain mode.
	Switcher []TenantOption `json:"switcher"`
	// Menu holds the tenant menu's links: the tenant's profile and the
	// page that registers a new tenant, when the panel has them.
	Menu []MenuItem `json:"menu"`
	// Searchable is set when there are more than ten tenants, so the
	// switcher filters them.
	Searchable bool `json:"searchable,omitzero"`
}

// TenantOption is one tenant in the switcher.
type TenantOption struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	URL       string `json:"url"`
	AvatarURL string `json:"avatarUrl,omitzero"`
}

// Panel identifies the panel a page belongs to.
type Panel struct {
	ID    string `json:"id"`
	Path  string `json:"path"`
	Brand string `json:"brand"`
	// Logo and DarkLogo are image URLs shown instead of the brand name.
	Logo     string `json:"logo,omitzero"`
	DarkLogo string `json:"darkLogo,omitzero"`
	Favicon  string `json:"favicon,omitzero"`
}

// NavGroup is a labelled group of navigation items. The first group may have
// no label.
type NavGroup struct {
	Label string `json:"label,omitzero"`
	Icon  string `json:"icon,omitzero"`
	// Collapsible groups can be folded away; the browser remembers each
	// group's state, starting from Collapsed.
	Collapsible bool      `json:"collapsible,omitzero"`
	Collapsed   bool      `json:"collapsed,omitzero"`
	Items       []NavItem `json:"items"`
}

// NavItem is one link in the sidebar.
type NavItem struct {
	// ID is stable per item: "resource.posts", "dashboard" or
	// "item.<label>". Badges are keyed by it.
	ID     string `json:"id"`
	Label  string `json:"label"`
	URL    string `json:"url"`
	Icon   string `json:"icon,omitzero"`
	Active bool   `json:"active"`
	// NewTab opens the link in a new browser tab.
	NewTab bool `json:"newTab,omitzero"`
	// Badge is set when the item has a badge, which arrives later in
	// Shared.Badges.
	Badge bool `json:"badge,omitzero"`
}

// Badge is a short count or label beside a navigation item.
type Badge struct {
	Text string `json:"text"`
	// Color is a semantic colour name, such as "danger".
	Color   string `json:"color,omitzero"`
	Tooltip string `json:"tooltip,omitzero"`
}

// MenuItem is an entry of the user menu.
type MenuItem struct {
	// Kind is "link" or "separator".
	Kind  MenuItemKind `json:"kind"`
	Label string       `json:"label,omitzero"`
	URL   string       `json:"url,omitzero"`
	Icon  string       `json:"icon,omitzero"`
	// NewTab opens the link in a new browser tab.
	NewTab bool `json:"newTab,omitzero"`
}

// MenuItemKind is the kind of a user menu entry.
type MenuItemKind string

const (
	MenuLink      MenuItemKind = "link"
	MenuSeparator MenuItemKind = "separator"
)

// User is the signed-in user as the shell shows it.
type User struct {
	Name      string `json:"name"`
	Email     string `json:"email,omitzero"`
	AvatarURL string `json:"avatarUrl,omitzero"`
}

// AuthLinks are the URLs of a panel's auth pages.
type AuthLinks struct {
	// Logout takes a POST.
	Logout  string `json:"logout,omitzero"`
	Profile string `json:"profile,omitzero"`
	// MFA is the two-factor authentication page, in a panel with MFA.
	MFA string `json:"mfa,omitzero"`
}

// Locale is the page's locale and the ones the user may switch to.
type Locale struct {
	// Code is the locale, such as "de".
	Code string `json:"code"`
	// Dir is the text direction: "ltr" or "rtl".
	Dir       string         `json:"dir"`
	Available []LocaleOption `json:"available"`
	// SwitchURL takes a POST of {"locale": code}.
	SwitchURL string `json:"switchUrl,omitzero"`
}

// LocaleOption is a locale the user may switch to.
type LocaleOption struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// Theme is a panel's colours, font and dark mode, as CSS custom
// properties (ADR-009).
type Theme struct {
	// Light and Dark map custom properties, such as "--primary", to values,
	// such as "oklch(55.8% 0.288 302.321)". Only what the panel sets is
	// listed; the app's own CSS supplies the rest.
	Light map[string]string `json:"light"`
	Dark  map[string]string `json:"dark"`
	// DarkMode is "off", "light", "dark" or "system". With "system" the
	// user may switch between light, dark and the system's choice.
	DarkMode DarkMode `json:"darkMode"`
	// Font is the font family the panel's text uses, if set.
	Font string `json:"font,omitzero"`
}

// DarkMode is a panel's dark-mode policy.
type DarkMode string

const (
	DarkModeOff    DarkMode = "off"
	DarkModeLight  DarkMode = "light"
	DarkModeDark   DarkMode = "dark"
	DarkModeSystem DarkMode = "system"
)

// LinkProps are the props of a "link" node: a text link, such as "Forgot
// your password?" under a login form.
type LinkProps struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	// Method is "post" for a link that posts, such as "Sign out", drawn
	// as a button; it is a plain link otherwise.
	Method string `json:"method,omitzero"`
}

// QRCodeProps are the props of an "mfa.qr-code" node: the code an
// authenticator app scans to add an account.
type QRCodeProps struct {
	// Image is the QR code, an SVG image in a data: URL.
	Image string `json:"image"`
	// Secret is the key for typing in by hand, in groups of four.
	Secret string `json:"secret"`
	// Label is the image's alternative text.
	Label string `json:"label"`
}

// RecoveryCodesProps are the props of an "mfa.recovery-codes" node: new
// recovery codes, shown once.
type RecoveryCodesProps struct {
	Codes []string `json:"codes"`
	// Filename is the name of the text file the codes download as.
	Filename string `json:"filename"`
}

// MFAMethodsProps are the props of an "mfa.methods" node: the user's
// two-factor methods, each with links to set it up or turn it off.
type MFAMethodsProps struct {
	Methods []MFAMethod `json:"methods"`
}

// MFAMethod is one two-factor method on the MFA page.
type MFAMethod struct {
	// ID is "app", "recovery" or "email".
	ID          string      `json:"id"`
	Label       string      `json:"label"`
	Description string      `json:"description,omitzero"`
	Enabled     bool        `json:"enabled"`
	Actions     []LinkProps `json:"actions"`
}

// ErrorProps are the props of an "error" node: the body of an error page.
type ErrorProps struct {
	Status  int    `json:"status"`
	Title   string `json:"title"`
	Message string `json:"message"`
	// HomeURL is the panel's dashboard, for a link back.
	HomeURL string `json:"homeUrl,omitzero"`
}

// Notification is a flash notification, shown as a toast.
type Notification struct {
	// Status is "success", "info", "warning" or "danger".
	Status Status `json:"status"`
	Title  string `json:"title"`
	Body   string `json:"body,omitzero"`
	// Actions are links shown with the notification, such as an export's
	// download.
	Actions []NotificationAction `json:"actions,omitzero"`
}

// NotificationAction is a link on a notification.
type NotificationAction struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	// NewTab opens the link in a new tab; a download opens in place.
	NewTab bool `json:"newTab,omitzero"`
}

// DatabaseNotification is a notification stored for a user and shown in
// the notifications sheet (ADR-014).
type DatabaseNotification struct {
	ID           string `json:"id"`
	Notification `json:",inline"`
	// ReadAt and CreatedAt are RFC 3339 times; ReadAt is empty while the
	// notification is unread.
	ReadAt    string `json:"readAt,omitzero"`
	CreatedAt string `json:"createdAt"`
}

// NotificationList answers GET /{panel}/-/notifications: the newest
// notifications first, a page at a time.
type NotificationList struct {
	Items  []DatabaseNotification `json:"items"`
	Unread int                    `json:"unread"`
	// Next is the cursor of the next page, sent back as ?before=, or empty
	// on the last page.
	Next string `json:"next,omitzero"`
}

// NotificationsConfig tells the shell how to show the notification bell.
type NotificationsConfig struct {
	// URL lists the notifications; read, read-all and delete are under it.
	URL string `json:"url"`
	// PollSeconds is how often the unread count reloads, or 0 when live
	// props refresh it instead.
	PollSeconds int `json:"pollSeconds"`
	// Live is set when the count is a live prop that broadcasts refresh.
	Live bool `json:"live,omitzero"`
}

// Status is a notification's tone.
type Status string

const (
	StatusSuccess Status = "success"
	StatusInfo    Status = "info"
	StatusWarning Status = "warning"
	StatusDanger  Status = "danger"
)

// Flash is the panel's flashed data, sent as the "tungsten" flash key.
type Flash struct {
	Notifications []Notification `json:"notifications"`
	// Action is the outcome of the action run that redirected here.
	Action *ActionOutcome `json:"action,omitzero"`
}

// FormProps are the props of a "form" node: the page form that holds a
// schema's fields as its children.
type FormProps struct {
	// Action is the URL the form submits to.
	Action string `json:"action"`
	// Method is "post" or "put".
	Method      string `json:"method"`
	SubmitLabel string `json:"submitLabel"`
	CancelURL   string `json:"cancelUrl,omitzero"`
	// Patches render the components that depend on other fields once for
	// each repeater item the form opens with, since items share one
	// template. Each has a Scope and is applied like an eval patch.
	Patches []Node `json:"patches,omitzero"`
	// Unguarded turns off the prompt about unsaved changes, for short
	// forms such as sign-in and challenge pages, whose links lead to other
	// auth pages.
	Unguarded bool `json:"unguarded,omitzero"`
}

// SectionProps are the props of a "layout.section" node.
type SectionProps struct {
	Heading     string `json:"heading,omitzero"`
	Description string `json:"description,omitzero"`
	Icon        string `json:"icon,omitzero"`
	// Aside puts the heading in a column beside the content.
	Aside       bool `json:"aside"`
	Collapsible bool `json:"collapsible"`
	// Collapsed starts a collapsible section closed.
	Collapsed bool `json:"collapsed"`
	Compact   bool `json:"compact"`
	// Columns is the grid of the section's children.
	Columns Grid `json:"columns"`
}

// GridProps are the props of a "layout.grid" node.
type GridProps struct {
	Columns Grid `json:"columns"`
}

// GroupProps are the props of a "layout.group" node: an unstyled container.
type GroupProps struct {
	Columns Grid `json:"columns"`
}

// FieldsetProps are the props of a "layout.fieldset" node.
type FieldsetProps struct {
	Legend  string `json:"legend"`
	Columns Grid   `json:"columns"`
}

// TabsProps are the props of a "layout.tabs" node. Its children are
// "layout.tab" nodes.
type TabsProps struct {
	Vertical bool `json:"vertical"`
}

// TabProps are the props of a "layout.tab" node.
type TabProps struct {
	Label   string `json:"label"`
	Icon    string `json:"icon,omitzero"`
	Badge   string `json:"badge,omitzero"`
	Columns Grid   `json:"columns"`
}

// WizardProps are the props of a "layout.wizard" node. Its children are
// "layout.step" nodes. On a page form, the wizard replaces the form's
// submit button with its own step buttons.
type WizardProps struct {
	// Skippable lets the user open any step without validating the ones
	// before it.
	Skippable bool `json:"skippable"`
	// StartOn is the index of the step shown first.
	StartOn     int    `json:"startOn"`
	SubmitLabel string `json:"submitLabel,omitzero"`
}

// StepProps are the props of a "layout.step" node.
type StepProps struct {
	Label       string `json:"label"`
	Description string `json:"description,omitzero"`
	Icon        string `json:"icon,omitzero"`
	Columns     Grid   `json:"columns"`
}

// ActionsProps are the props of a "layout.actions" node: a row of actions
// inside a schema. Its children are the action nodes.
type ActionsProps struct {
	// Alignment is "start", "center", "end" or "between".
	Alignment string `json:"alignment"`
}

// TextProps are the props of a "field.text" node: a label and read-only
// text, which holds no state.
type TextProps struct {
	Label      string `json:"label,omitzero"`
	Content    string `json:"content"`
	HelperText string `json:"helperText,omitzero"`
}

// FieldProps are the props every field shares.
type FieldProps struct {
	Label       string `json:"label"`
	HiddenLabel bool   `json:"hiddenLabel,omitzero"`
	HelperText  string `json:"helperText,omitzero"`
	Hint        string `json:"hint,omitzero"`
	Required    bool   `json:"required"`
	ReadOnly    bool   `json:"readOnly,omitzero"`
	Autofocus   bool   `json:"autofocus,omitzero"`
	// Default is the value a new repeater item starts with.
	Default any `json:"default,omitzero"`
}

// TextInputProps are the props of a "field.text-input" node.
type TextInputProps struct {
	FieldProps `json:",inline"`
	// InputType is the HTML input type: "text", "email", "url", "tel",
	// "password" or "number". A number input sends numbers, or null when
	// empty.
	InputType   string `json:"inputType"`
	Placeholder string `json:"placeholder,omitzero"`
	MaxLength   int    `json:"maxLength,omitzero"`
	MinLength   int    `json:"minLength,omitzero"`
	// Min, Max and Step bound a number input.
	Min  *float64 `json:"min,omitzero"`
	Max  *float64 `json:"max,omitzero"`
	Step *float64 `json:"step,omitzero"`
	// Prefix and Suffix are text shown inside the input, before and after
	// the value; the icons are icon names.
	Prefix     string `json:"prefix,omitzero"`
	Suffix     string `json:"suffix,omitzero"`
	PrefixIcon string `json:"prefixIcon,omitzero"`
	SuffixIcon string `json:"suffixIcon,omitzero"`
	// Mask formats the value as it is typed: "0" is a digit, "a" a letter,
	// "*" any letter or digit, and "\\" escapes the next character. Every
	// other character is a literal, such as "000-0000".
	Mask string `json:"mask,omitzero"`
	// Revealable adds a button that shows a password.
	Revealable   bool   `json:"revealable,omitzero"`
	Autocomplete string `json:"autocomplete,omitzero"`
}

// TextareaProps are the props of a "field.textarea" node.
type TextareaProps struct {
	FieldProps  `json:",inline"`
	Placeholder string `json:"placeholder,omitzero"`
	Rows        int    `json:"rows"`
	// Autosize grows the textarea with its content.
	Autosize  bool `json:"autosize,omitzero"`
	MaxLength int  `json:"maxLength,omitzero"`
	MinLength int  `json:"minLength,omitzero"`
}

// SelectProps are the props of a "field.select" node.
type SelectProps struct {
	FieldProps  `json:",inline"`
	Placeholder string   `json:"placeholder,omitzero"`
	Options     []Option `json:"options"`
	// Searchable lets the user type to filter the options.
	Searchable bool `json:"searchable,omitzero"`
	// Multiple makes the value a list of option values.
	Multiple bool `json:"multiple,omitzero"`
	// Remote means the options are searched on the server, through the
	// panel's options endpoint; Options then holds only the chosen
	// values' options, so their labels show.
	Remote bool `json:"remote,omitzero"`
}

// Option is one choice of a select, radio, checkbox list, toggle buttons
// field or filter.
type Option struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description,omitzero"`
	Icon        string `json:"icon,omitzero"`
	// Color is a theme color name, such as "primary" or "danger".
	Color    string `json:"color,omitzero"`
	Disabled bool   `json:"disabled,omitzero"`
}

// ToggleProps are the props of a "field.toggle" node.
type ToggleProps struct {
	FieldProps `json:",inline"`
}

// CheckboxProps are the props of a "field.checkbox" node.
type CheckboxProps struct {
	FieldProps `json:",inline"`
}

// RadioProps are the props of a "field.radio" node.
type RadioProps struct {
	FieldProps `json:",inline"`
	Options    []Option `json:"options"`
	// Inline puts the options side by side.
	Inline bool `json:"inline"`
}

// CheckboxListProps are the props of a "field.checkbox-list" node. Its
// value is a list of option values.
type CheckboxListProps struct {
	FieldProps `json:",inline"`
	Options    []Option `json:"options"`
	// Columns is the number of columns the options are laid out in.
	Columns int `json:"columns"`
	// Searchable adds a box that filters the options.
	Searchable bool `json:"searchable"`
	// BulkToggleable adds "Select all" and "Deselect all".
	BulkToggleable bool `json:"bulkToggleable"`
}

// ToggleButtonsProps are the props of a "field.toggle-buttons" node. Its
// value is an option value, or a list of them when Multiple is set.
type ToggleButtonsProps struct {
	FieldProps `json:",inline"`
	Options    []Option `json:"options"`
	Multiple   bool     `json:"multiple"`
	// Grouped joins the buttons into one control.
	Grouped bool `json:"grouped"`
}

// DateTimePickerProps are the props of a "field.date-time-picker" node.
// Values are ISO-8601 text: "2026-12-03", "14:30:00", or a UTC timestamp
// such as "2026-12-03T14:30:00Z".
type DateTimePickerProps struct {
	FieldProps `json:",inline"`
	// Mode is "date", "time" or "datetime".
	Mode        string `json:"mode"`
	Placeholder string `json:"placeholder,omitzero"`
	// Min and Max bound the value, in the same format as the value.
	Min     string `json:"min,omitzero"`
	Max     string `json:"max,omitzero"`
	Seconds bool   `json:"seconds"`
	// Native uses the browser's own date and time inputs.
	Native bool `json:"native"`
	// FirstDayOfWeek is 0 for Sunday to 6 for Saturday.
	FirstDayOfWeek int `json:"firstDayOfWeek"`
}

// TagsInputProps are the props of a "field.tags-input" node. Its value is
// a list of strings.
type TagsInputProps struct {
	FieldProps  `json:",inline"`
	Placeholder string   `json:"placeholder,omitzero"`
	Suggestions []string `json:"suggestions,omitzero"`
	// SplitKeys are the keys that finish a tag, such as "Enter" and ",".
	SplitKeys []string `json:"splitKeys"`
}

// KeyValueProps are the props of a "field.key-value" node. Its value is an
// object of string keys and values.
type KeyValueProps struct {
	FieldProps       `json:",inline"`
	KeyLabel         string `json:"keyLabel"`
	ValueLabel       string `json:"valueLabel"`
	KeyPlaceholder   string `json:"keyPlaceholder,omitzero"`
	ValuePlaceholder string `json:"valuePlaceholder,omitzero"`
	AddLabel         string `json:"addLabel"`
	Addable          bool   `json:"addable"`
	Deletable        bool   `json:"deletable"`
	EditableKeys     bool   `json:"editableKeys"`
}

// ColorPickerProps are the props of a "field.color-picker" node.
type ColorPickerProps struct {
	FieldProps `json:",inline"`
	// Format is "hex", "rgb", "rgba" or "hsl".
	Format string `json:"format"`
}

// OneTimeCodeProps are the props of a "field.one-time-code" node: a code
// typed into one box per character, such as a two-factor code.
type OneTimeCodeProps struct {
	FieldProps `json:",inline"`
	Length     int `json:"length"`
	// Pattern is "digits" or "alphanumeric".
	Pattern string `json:"pattern"`
}

// HiddenProps are the props of a "field.hidden" node.
type HiddenProps struct {
	FieldProps `json:",inline"`
}

// RepeaterProps are the props of a "field.repeater" node. Its value is a
// list of items; its children are the item template, whose paths contain
// "*" where the item's index goes.
type RepeaterProps struct {
	FieldProps `json:",inline"`
	// Simple items are single values rather than objects; the template is
	// one field whose path is "<name>.*".
	Simple      bool   `json:"simple"`
	MinItems    int    `json:"minItems,omitzero"`
	MaxItems    int    `json:"maxItems,omitzero"`
	Addable     bool   `json:"addable"`
	Deletable   bool   `json:"deletable"`
	Reorderable bool   `json:"reorderable"`
	Cloneable   bool   `json:"cloneable"`
	Collapsible bool   `json:"collapsible"`
	AddLabel    string `json:"addLabel"`
	// ItemLabel is the path, inside an item, of the value that titles it.
	ItemLabel string `json:"itemLabel,omitzero"`
	// ItemKey is the key, inside an item, of the related record's key, for
	// a repeater that saves to a relationship. A cloned item drops it, so it
	// saves as a new record.
	ItemKey string `json:"itemKey,omitzero"`
	// Columns is the grid of each item's fields.
	Columns Grid `json:"columns"`
}

// BuilderProps are the props of a "field.builder" node. Its value is a list
// of blocks, each {"type": <block name>, "data": {...}}; its children are
// "builder.block" nodes, one per kind of block, whose children are the
// block's fields with paths such as "content.*.data.title".
type BuilderProps struct {
	FieldProps  `json:",inline"`
	MinItems    int  `json:"minItems,omitzero"`
	MaxItems    int  `json:"maxItems,omitzero"`
	Addable     bool `json:"addable"`
	Deletable   bool `json:"deletable"`
	Reorderable bool `json:"reorderable"`
	Cloneable   bool `json:"cloneable"`
	Collapsible bool `json:"collapsible"`
	// Collapsed starts existing blocks folded away.
	Collapsed bool   `json:"collapsed,omitzero"`
	AddLabel  string `json:"addLabel"`
}

// BuilderBlockProps are the props of a "builder.block" node: one kind of
// block a builder holds.
type BuilderBlockProps struct {
	// Name is the block's type, stored in each item's "type".
	Name  string `json:"name"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitzero"`
	// ItemLabel is the path, inside the block's data, of the value that
	// titles an item.
	ItemLabel string `json:"itemLabel,omitzero"`
	// MaxItems allows at most that many blocks of this kind.
	MaxItems int `json:"maxItems,omitzero"`
	// Columns is the grid of the block's fields.
	Columns Grid `json:"columns"`
}

// RichEditorProps are the props of a "field.rich-editor" node. Its value is
// HTML, sanitized on the server; an empty document is "".
type RichEditorProps struct {
	FieldProps  `json:",inline"`
	Placeholder string `json:"placeholder,omitzero"`
	// Toolbar lists the buttons shown, in order; "|" separates groups.
	Toolbar   []string `json:"toolbar"`
	MaxLength int      `json:"maxLength,omitzero"`
}

// MarkdownEditorProps are the props of a "field.markdown-editor" node. Its
// value is Markdown text.
type MarkdownEditorProps struct {
	FieldProps  `json:",inline"`
	Placeholder string `json:"placeholder,omitzero"`
	// Toolbar lists the buttons shown, in order; "|" separates groups.
	Toolbar   []string `json:"toolbar"`
	Rows      int      `json:"rows"`
	MaxLength int      `json:"maxLength,omitzero"`
}

// CodeEditorProps are the props of a "field.code-editor" node. Its value is
// the code as text.
type CodeEditorProps struct {
	FieldProps `json:",inline"`
	// Language picks the syntax highlighting, such as "json" or "go"; ""
	// is plain text.
	Language CodeLanguage `json:"language,omitzero"`
	// Wrap wraps long lines instead of scrolling.
	Wrap bool `json:"wrap,omitzero"`
	// LineNumbers shows the gutter with line numbers.
	LineNumbers bool `json:"lineNumbers"`
	// MinHeight and MaxHeight bound the editor's height in pixels.
	MinHeight int `json:"minHeight,omitzero"`
	MaxHeight int `json:"maxHeight,omitzero"`
}

// CodeLanguage is a code editor's language.
type CodeLanguage string

const (
	CodeCSS        CodeLanguage = "css"
	CodeGo         CodeLanguage = "go"
	CodeHTML       CodeLanguage = "html"
	CodeJavaScript CodeLanguage = "javascript"
	CodeJSON       CodeLanguage = "json"
	CodeMarkdown   CodeLanguage = "markdown"
	CodePHP        CodeLanguage = "php"
	CodePython     CodeLanguage = "python"
	CodeSQL        CodeLanguage = "sql"
	CodeTypeScript CodeLanguage = "typescript"
	CodeXML        CodeLanguage = "xml"
	CodeYAML       CodeLanguage = "yaml"
)

// TableProps are the props of a "table" node. Its children are the columns.
// Its slots hold the "filters", the "recordActions" of each row, the
// "headerActions" above the table and the "bulkActions" for selected rows.
type TableProps struct {
	// TableID names the table's data prop: data.tables.<TableID>.
	TableID        string `json:"tableId"`
	PerPageOptions []int  `json:"perPageOptions"`
	// Reloads are other props reloaded with the rows, such as the data
	// of header widgets the table is exposed to (ExposeToWidgets).
	Reloads []string `json:"reloads,omitzero"`
	// Pagination is "length-aware", which counts the records, or "simple",
	// which only knows whether another page follows.
	Pagination Pagination `json:"pagination"`
	// Searchable shows the global search box.
	Searchable bool `json:"searchable"`
	// Selectable shows row checkboxes, for the bulk actions.
	Selectable bool `json:"selectable"`
	// PollMS reloads the rows every PollMS milliseconds; 0 never.
	PollMS int `json:"pollMs,omitzero"`
	// Persist means the server keeps the table's last state in the session
	// and restores it for a URL with no table parameters. The browser then
	// sends "page=1" for the default state, so that it is kept too.
	Persist    bool            `json:"persist,omitzero"`
	EmptyState TableEmptyState `json:"emptyState"`
	// Tabs are shown above the table; the first is the default.
	Tabs []TableTab `json:"tabs,omitzero"`
	// ParamPrefix prefixes the table's query-string parameters, such as
	// "comments_" for comments_page, so a relation manager's table keeps
	// its state apart from the page's other tables.
	ParamPrefix string `json:"paramPrefix,omitzero"`
	// Groups are the columns the user may group the rows by, sent in the
	// "group" parameter. They render with the table-grouping item.
	Groups []TableGroupOption `json:"groups,omitzero"`
	// DefaultGroup is the group used when the URL names none; "none" in
	// the URL turns it off.
	DefaultGroup string `json:"defaultGroup,omitzero"`
	// Summaries is set when a column summarizes its values; they arrive in
	// TableData.Summaries and render with the table-summaries item.
	Summaries bool `json:"summaries,omitzero"`
	// Reorderable is set when the user may drag rows into a new order,
	// with the table-reorder item: the table has an order column and the
	// user has the Reorder ability.
	Reorderable bool `json:"reorderable,omitzero"`
}

// TableGroupOption is a column a table's rows can be grouped by.
type TableGroupOption struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// Pagination is how a table pages its records.
type Pagination string

const (
	PaginationLengthAware Pagination = "length-aware"
	PaginationSimple      Pagination = "simple"
)

// TableEmptyState is what a table shows when it has no rows.
type TableEmptyState struct {
	Heading     string `json:"heading"`
	Description string `json:"description,omitzero"`
	Icon        string `json:"icon,omitzero"`
}

// TableTab is one tab above a table. A tab with a badge has its count in
// the deferred data.tabs.<tableId> prop.
type TableTab struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitzero"`
	Badge bool   `json:"badge,omitzero"`
}

// ColumnProps are the props every column shares.
type ColumnProps struct {
	// Name is the column's key in each row's cells.
	Name     string `json:"name"`
	Label    string `json:"label"`
	Sortable bool   `json:"sortable"`
	// Searchable is "global" for the search box, "individual" for a search
	// box of its own, "both", or "" for neither.
	Searchable SearchMode `json:"searchable,omitzero"`
	// Toggleable columns can be hidden by the user; HiddenByDefault ones
	// start hidden.
	Toggleable      bool  `json:"toggleable,omitzero"`
	HiddenByDefault bool  `json:"hiddenByDefault,omitzero"`
	Align           Align `json:"align,omitzero"`
	// Width is a CSS width, such as "10rem".
	Width string `json:"width,omitzero"`
	// VisibleFrom is the breakpoint from which the column shows, such as
	// "md".
	VisibleFrom string `json:"visibleFrom,omitzero"`
	// Wrap lets the cell's text wrap instead of staying on one line.
	Wrap bool `json:"wrap,omitzero"`
	// NewTab opens the cells' URLs in a new tab.
	NewTab bool `json:"newTab,omitzero"`
}

// SearchMode is how a column takes part in search.
type SearchMode string

const (
	SearchGlobal     SearchMode = "global"
	SearchIndividual SearchMode = "individual"
	SearchBoth       SearchMode = "both"
)

// Align is a column's horizontal alignment.
type Align string

const (
	AlignStart  Align = "start"
	AlignCenter Align = "center"
	AlignEnd    Align = "end"
)

// TextColumnProps are the props of a "column.text" or "column.badge" node.
type TextColumnProps struct {
	ColumnProps `json:",inline"`
}

// IconColumnProps are the props of a "column.icon" or "column.boolean"
// node. Each cell carries its icon and colour.
type IconColumnProps struct {
	ColumnProps `json:",inline"`
	// Size is "sm", "md" or "lg".
	Size string `json:"size"`
}

// ImageColumnProps are the props of a "column.image" node. Each cell's
// Image is the image's URL.
type ImageColumnProps struct {
	ColumnProps `json:",inline"`
	Circular    bool `json:"circular"`
	// Size is the image's height in pixels.
	Size int `json:"size"`
}

// ColorColumnProps are the props of a "column.color" node. Each cell's Text
// is a CSS colour.
type ColorColumnProps struct {
	ColumnProps `json:",inline"`
}

// FilterProps are the props every filter shares.
type FilterProps struct {
	// Name is the filter's key in the table state's filters.
	Name  string `json:"name"`
	Label string `json:"label"`
	// Live applies the filter as soon as it changes, rather than on the
	// filters' Apply button.
	Live bool `json:"live,omitzero"`
}

// SelectFilterProps are the props of a "filter.select" node. Its state is
// an option value, or a list of them when Multiple is set.
type SelectFilterProps struct {
	FilterProps `json:",inline"`
	Options     []Option `json:"options"`
	Multiple    bool     `json:"multiple"`
	Placeholder string   `json:"placeholder"`
}

// TernaryFilterProps are the props of a "filter.ternary" node. Its state is
// "1", "0", or absent for no filtering.
type TernaryFilterProps struct {
	FilterProps `json:",inline"`
	Placeholder string `json:"placeholder"`
	TrueLabel   string `json:"trueLabel"`
	FalseLabel  string `json:"falseLabel"`
}

// DateRangeFilterProps are the props of a "filter.date-range" node. Its
// state is {from, until}, each a date such as "2026-12-03" or absent.
type DateRangeFilterProps struct {
	FilterProps `json:",inline"`
}

// QueryBuilderFilterProps are the props of a "filter.query-builder" node.
// Its state is a QueryNode group as JSON text: groups of rules joined by
// "and" or "or", nested up to MaxDepth groups deep.
type QueryBuilderFilterProps struct {
	FilterProps `json:",inline"`
	Constraints []QueryConstraint `json:"constraints"`
	// MaxDepth is how many groups deep rules may be nested, the outer
	// group not counted.
	MaxDepth int `json:"maxDepth"`
	// MaxRules is the most rules the filter takes, in every group.
	MaxRules int `json:"maxRules"`
}

// QueryConstraint is a column a query builder's rules can test.
type QueryConstraint struct {
	Name      string          `json:"name"`
	Label     string          `json:"label"`
	Operators []QueryOperator `json:"operators"`
}

// QueryOperator is one test a constraint offers, such as "contains".
type QueryOperator struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// NotLabel is the label of the test turned around, such as "does not
	// contain".
	NotLabel string `json:"notLabel"`
	// Input is the value the test takes: "text", "number", "date",
	// "month", "year", "select", "multiselect" or "none".
	Input   QueryInput `json:"input"`
	Options []Option   `json:"options,omitzero"`
}

// QueryInput is the kind of value a query operator takes.
type QueryInput string

const (
	QueryInputText        QueryInput = "text"
	QueryInputNumber      QueryInput = "number"
	QueryInputDate        QueryInput = "date"
	QueryInputMonth       QueryInput = "month"
	QueryInputYear        QueryInput = "year"
	QueryInputSelect      QueryInput = "select"
	QueryInputMultiselect QueryInput = "multiselect"
	QueryInputNone        QueryInput = "none"
)

// QueryNode is a query builder group or rule. A group has a Type, "and"
// or "or", and Rules; a rule has a Constraint, an Operator, a Value (text,
// or a list of text for a multiselect) and Not to turn it around.
type QueryNode struct {
	Type       string      `json:"type,omitzero"`
	Rules      []QueryNode `json:"rules,omitzero"`
	Constraint string      `json:"constraint,omitzero"`
	Operator   string      `json:"operator,omitzero"`
	Not        bool        `json:"not,omitzero"`
	Value      any         `json:"value,omitzero"`
}

// FormFilterProps are the props of a "filter.form" node. Its children are
// form fields whose paths start with the filter's name, and its state is an
// object of their values.
type FormFilterProps struct {
	FilterProps `json:",inline"`
}

// ActionProps are the props of an "action" node.
type ActionProps struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitzero"`
	// Color is "primary", "danger" or "gray".
	Color string `json:"color"`
	// Kind is "url" for actions that navigate and "run" for actions that
	// post to the panel's action endpoint.
	Kind string `json:"kind"`
	// URL is the link of a page-level URL action. Record actions carry their
	// URL per row instead.
	URL                  string `json:"url,omitzero"`
	RequiresConfirmation bool   `json:"requiresConfirmation"`
	ModalHeading         string `json:"modalHeading,omitzero"`
	ModalDescription     string `json:"modalDescription,omitzero"`
	ModalSubmitLabel     string `json:"modalSubmitLabel,omitzero"`
	// DeselectAfter clears a bulk action's selection when it succeeds.
	DeselectAfter bool `json:"deselectAfter,omitzero"`
	// Modal is set when the action opens a modal form. The browser asks
	// /-/actions/mount for the form before showing it.
	Modal *ActionModal `json:"modal,omitzero"`
	// DeepLinkable actions open from ?action=<id>&record=<key> on page
	// load. A deep link only opens the modal; it never runs the action.
	DeepLinkable bool `json:"deepLinkable,omitzero"`
	// TableQuery makes a table header action send the table's current
	// query, sort included, as an "all matching" selection, as the export
	// action does.
	TableQuery bool `json:"tableQuery,omitzero"`
	// Disabled shows the action without letting it run, and Tooltip says
	// why: the user may not run it, and the denial gave a reason.
	Disabled bool   `json:"disabled,omitzero"`
	Tooltip  string `json:"tooltip,omitzero"`
}

// ActionModal describes an action's modal.
type ActionModal struct {
	Heading     string `json:"heading,omitzero"`
	Description string `json:"description,omitzero"`
	// Width is "sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl" or "full".
	Width string `json:"width"`
	// SlideOver opens the modal as a sheet from the side of the screen.
	SlideOver bool `json:"slideOver,omitzero"`
	// SubmitLabel is the submit button's label; "" means the modal only
	// shows information and has no submit button.
	SubmitLabel string `json:"submitLabel,omitzero"`
	CancelLabel string `json:"cancelLabel"`
	// ConfirmClose asks before closing the modal with unsaved input.
	ConfirmClose bool `json:"confirmClose,omitzero"`
	// Danger styles the submit button as destructive.
	Danger bool `json:"danger,omitzero"`
}

// TableData is the data.tables.<id> prop: one page of rows and the state
// that produced it.
type TableData struct {
	Rows  []Row      `json:"rows"`
	Meta  TableMeta  `json:"meta"`
	State TableState `json:"state"`
	// Groups describes the groups of the page's rows, in order, when the
	// rows are grouped. A group may go on from the page before or onto
	// the next. Like Summaries, it is always sent, null when unused:
	// Inertia merges a partial reload into the props it has, so a missing
	// key would keep its old value.
	Groups []RowGroup `json:"groups"`
	// Summaries holds the columns' summaries, when any column has them.
	Summaries *TableSummaries `json:"summaries"`
}

// RowGroup is a group of rows with the same value in the grouped column.
type RowGroup struct {
	// Key is the group's value, as rows name it in Row.Group.
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description,omitzero"`
	// Count is the number of records in the group, on every page, or -1
	// when the table's source can't count them.
	Count int `json:"count"`
	// Summaries are the group's summaries by column name, over all its
	// records.
	Summaries map[string][]SummaryValue `json:"summaries,omitzero"`
}

// TableSummaries are the columns' summaries by column name: over the rows
// of the page, when there is more than one page, and over every matching
// record. Page is null, not left out, when there is one page: a partial
// reload keeps the value of a key it doesn't get.
type TableSummaries struct {
	Page *map[string][]SummaryValue `json:"page"`
	All  map[string][]SummaryValue  `json:"all"`
}

// SummaryValue is one formatted summary, such as {Sum, 1,204}.
type SummaryValue struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// Row is one record in a table, already formatted on the server.
type Row struct {
	Key string `json:"key"`
	// Title names the record, as its page does, for a confirmation that
	// should say which record it is about.
	Title string `json:"title,omitzero"`
	// Group is the key of the row's group, when the rows are grouped.
	Group string `json:"group,omitzero"`
	// Cells holds the visible columns' cells by column name.
	Cells map[string]Cell `json:"cells"`
	// Actions holds the row's visible record actions by action name.
	Actions map[string]RowAction `json:"actions"`
}

// Cell is one formatted table cell.
type Cell struct {
	// Text is the formatted value; for a colour column, the colour.
	Text string `json:"text"`
	// HTML, when set, is shown instead of Text: rendered Markdown or rich
	// editor content, sanitized on the server.
	HTML        string `json:"html,omitzero"`
	Description string `json:"description,omitzero"`
	// Color is a theme colour name, such as "success".
	Color   string `json:"color,omitzero"`
	Icon    string `json:"icon,omitzero"`
	URL     string `json:"url,omitzero"`
	Tooltip string `json:"tooltip,omitzero"`
	// Image is the URL of an image column's image.
	Image string `json:"image,omitzero"`
	// Items are a badge column's values, one badge each, when the value is
	// a list, such as a post's tags.
	Items []string `json:"items,omitzero"`
}

// RowAction is a record action's state for one row.
type RowAction struct {
	Disabled bool `json:"disabled"`
	// Tooltip says why a disabled action may not run, when its denial gave
	// a reason.
	Tooltip string `json:"tooltip,omitzero"`
	// URL is set for URL actions, such as the edit link.
	URL string `json:"url,omitzero"`
}

// TableMeta describes the page of rows.
type TableMeta struct {
	Page    int `json:"page"`
	PerPage int `json:"perPage"`
	// Total and LastPage are -1 under simple pagination, which doesn't
	// count the records.
	Total    int `json:"total"`
	LastPage int `json:"lastPage"`
	// From and To are the 1-based positions of the first and last rows, or 0
	// on an empty page.
	From int `json:"from"`
	To   int `json:"to"`
	// HasMore reports whether a page follows this one.
	HasMore bool `json:"hasMore"`
}

// TableState is the table's query-string state, after validation.
type TableState struct {
	// Sort is the sorted column, prefixed with "-" when descending, or empty.
	Sort    string `json:"sort"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage"`
	// Search is the global search term.
	Search string `json:"search"`
	// SearchColumns holds the per-column search terms by column name.
	SearchColumns map[string]string `json:"searchColumns"`
	// Filters holds the active filters' states by filter name.
	Filters map[string]any `json:"filters"`
	// Tab is the active tab's ID, or "" for a table without tabs.
	Tab string `json:"tab,omitzero"`
	// Columns lists the changes to the toggleable columns' default
	// visibility, as sent in the "cols" parameter: "-name" hides a column,
	// "name" shows one that is hidden by default.
	Columns []string `json:"columns"`
	// Hidden lists the names of the columns not shown.
	Hidden []string `json:"hidden"`
	// Indicators describe the active filters, for chips that remove them.
	Indicators []FilterIndicator `json:"indicators"`
	// Group is the grouped column, prefixed with "-" for descending
	// groups, "none" when the default group is turned off, or "" for the
	// default.
	Group string `json:"group"`
	// Reordering is set while the rows are shown for dragging into a new
	// order: by the order column, without search or filters.
	Reordering bool `json:"reordering"`
}

// FilterIndicator is a removable description of an active filter.
type FilterIndicator struct {
	// Filter is the filter's name.
	Filter string `json:"filter"`
	// Field is the path, inside a form filter's state, that removing the
	// indicator clears; "" clears the whole filter.
	Field string `json:"field,omitzero"`
	Label string `json:"label"`
}

// PageRef identifies the page a request comes from. The signature binds it
// to the signed-in user, the record and the operation (ADR-001).
type PageRef struct {
	Route     string `json:"route"`
	PageKey   string `json:"pageKey"`
	Signature string `json:"signature"`
}

// OptionsRequest is the body the browser posts to /{panel}/-/options to
// search a select's options on the server. The form's state is sent so
// the server sees whether the field is visible.
type OptionsRequest struct {
	PageRef `json:",inline"`
	Schema  string `json:"schema"`
	// Field is the field's node ID, such as "form.author_id".
	Field  string         `json:"field"`
	Search string         `json:"search"`
	State  map[string]any `json:"state"`
	// Mounted names the action whose modal form the field is in, or is
	// nil for the page's own form.
	Mounted *ActionCall `json:"mounted,omitzero"`
}

// OptionsResult is the response to an OptionsRequest: at most 50 options,
// and whether more match.
type OptionsResult struct {
	Options []Option `json:"options"`
	HasMore bool     `json:"hasMore"`
}

// UploadRequest names the file upload field a file is staged for. The
// browser posts it as the "request" part of a multipart body to
// /{panel}/-/uploads, with the file as the "file" part (ADR-015).
type UploadRequest struct {
	PageRef `json:",inline"`
	Schema  string         `json:"schema"`
	Field   string         `json:"field"`
	State   map[string]any `json:"state"`
	Mounted *ActionCall    `json:"mounted,omitzero"`
}

// UploadedFile is one file of a file upload field's state: a staged file,
// with the token the uploads endpoint gave it, or a saved one, with its
// path on the field's disk.
type UploadedFile struct {
	Token string `json:"token,omitzero"`
	Path  string `json:"path,omitzero"`
	Name  string `json:"name"`
	Size  int64  `json:"size,omitzero"`
	Mime  string `json:"mime,omitzero"`
	// URL shows or downloads the file, when the disk serves one.
	URL string `json:"url,omitzero"`
}

// FileUploadProps are the props of a "field.file-upload" node. Its value
// is a list of UploadedFile.
type FileUploadProps struct {
	FieldProps `json:",inline"`
	Multiple   bool `json:"multiple,omitzero"`
	MaxFiles   int  `json:"maxFiles,omitzero"`
	// Accept lists the MIME types and extensions the file picker offers,
	// such as "image/*".
	Accept []string `json:"accept,omitzero"`
	// MaxSize is the largest file allowed, in kilobytes.
	MaxSize      int  `json:"maxSize,omitzero"`
	Image        bool `json:"image,omitzero"`
	Reorderable  bool `json:"reorderable,omitzero"`
	Downloadable bool `json:"downloadable,omitzero"`
	Openable     bool `json:"openable,omitzero"`
}

// EvalRequest is the body the browser posts to /{panel}/-/eval when a live
// field changes (ADR-002).
type EvalRequest struct {
	PageRef `json:",inline"`
	// Schema is the schema on the page, such as "form".
	Schema string `json:"schema"`
	// Changed is the concrete state path that changed, such as
	// "items.2.title".
	Changed string         `json:"changed"`
	State   map[string]any `json:"state"`
	// Mounted names the action whose modal form the field is in, or is
	// nil for the page's own form.
	Mounted *ActionCall `json:"mounted,omitzero"`
}

// EvalResult is the response to an EvalRequest.
type EvalResult struct {
	// Set holds values to write into the form state, by concrete path.
	Set map[string]any `json:"set"`
	// Patch holds re-rendered nodes, which replace the nodes with the same
	// IDs, in the repeater item named by their Scope when they have one.
	Patch []Node `json:"patch"`
}

// StepRequest is the body the browser posts to /{panel}/-/validate-step
// before it leaves a wizard step. A valid step answers 204; an invalid one
// answers 422 with the errors.
type StepRequest struct {
	PageRef `json:",inline"`
	Schema  string `json:"schema"`
	// Step is the step's node ID.
	Step  string         `json:"step"`
	State map[string]any `json:"state"`
	// Mounted names the action whose modal form the wizard is in, or is
	// nil for the page's own form.
	Mounted *ActionCall `json:"mounted,omitzero"`
}

// ActionCall names a mounted action: which action, on which records, and
// the actions under it on the stack (ADR-007).
type ActionCall struct {
	// Action is the action's node ID, such as "table.main.record.delete".
	// A nested action's ID is its parent's, a slash and its name, such as
	// "table.main.record.edit/preview".
	Action string `json:"action"`
	// RecordKey is the key of the row the action runs on.
	RecordKey string `json:"recordKey"`
	// Selection is the records a bulk action runs on.
	Selection *Selection `json:"selection,omitzero"`
	// Stack holds the actions under a nested action, bottom first, with
	// the state of their modal forms.
	Stack []ActionFrame `json:"stack,omitzero"`
}

// ActionFrame is an action under a nested action, with its form's state.
type ActionFrame struct {
	Action string         `json:"action"`
	Data   map[string]any `json:"data"`
}

// ActionRun is the body the browser posts to /{panel}/-/actions/run.
type ActionRun struct {
	// PageRef identifies the page the action is on.
	PageRef    `json:",inline"`
	ActionCall `json:",inline"`
	// Data is the state of the action's modal form.
	Data map[string]any `json:"data"`
}

// MountRequest is the body the browser posts to /{panel}/-/actions/mount
// before it shows an action's modal form.
type MountRequest struct {
	PageRef    `json:",inline"`
	ActionCall `json:",inline"`
}

// MountResult is the answer to a MountRequest: the modal's form and its
// starting state.
type MountResult struct {
	// Schema is the form's schema ID, sent back in eval and step requests.
	Schema string `json:"schema"`
	// Operation is the form's operation, for conditions: "create", "edit",
	// "view", or a custom action's name.
	Operation string         `json:"operation"`
	Form      []Node         `json:"form"`
	Data      map[string]any `json:"data"`
	// Patches render the components that depend on other fields once for
	// each repeater item the form opens with, as FormProps.Patches does.
	Patches []Node `json:"patches,omitzero"`
	// Footer holds the actions the modal's footer offers, nested under
	// this one.
	Footer []Node `json:"footer"`
}

// ActionOutcome tells the browser what became of a run, in the flash. The
// modal stays open unless the status is "success" or "cancelled".
type ActionOutcome struct {
	// Action is the action's node ID.
	Action string        `json:"action"`
	Status OutcomeStatus `json:"status"`
	// CancelParents closes the modals under the action too.
	CancelParents bool `json:"cancelParents,omitzero"`
}

// OutcomeStatus is how an action run ended.
type OutcomeStatus string

const (
	OutcomeSuccess   OutcomeStatus = "success"
	OutcomeHalted    OutcomeStatus = "halted"
	OutcomeCancelled OutcomeStatus = "cancelled"
	OutcomeFailed    OutcomeStatus = "failed"
)

// Selection is the records a bulk action runs on: the listed keys, or, when
// All is set, every record the table's query matches except the listed
// ones.
type Selection struct {
	Keys []string `json:"keys,omitzero"`
	All  bool     `json:"all,omitzero"`
	// Except lists keys left out of an "all matching" selection.
	Except []string `json:"except,omitzero"`
	// Query is the table's query string the selection was made under, such
	// as "tab=drafts&search=go". The server parses it with the table's
	// allowlist, as it parses the list page's URL.
	Query string `json:"query,omitzero"`
}

// EntryProps are the props every infolist entry shares. An entry shows a
// value of the record, formatted on the server.
type EntryProps struct {
	// Name is the entry's state path, such as "author.name", relative to
	// its repeatable entry's item.
	Name        string `json:"name"`
	Label       string `json:"label"`
	HiddenLabel bool   `json:"hiddenLabel,omitzero"`
	// InlineLabel puts the label beside the value instead of above it.
	InlineLabel bool   `json:"inlineLabel,omitzero"`
	HelperText  string `json:"helperText,omitzero"`
	Tooltip     string `json:"tooltip,omitzero"`
	// Copyable adds a button that copies the value's Copy text.
	Copyable bool `json:"copyable,omitzero"`
	// Placeholder is shown when the value is blank.
	Placeholder string `json:"placeholder"`
	// NewTab opens the value's URL in a new browser tab.
	NewTab bool `json:"newTab,omitzero"`
}

// EntryValue is an entry's formatted value.
type EntryValue struct {
	Text string `json:"text,omitzero"`
	// HTML, when set, is shown instead of Text: rendered Markdown or rich
	// editor content, sanitized on the server.
	HTML string `json:"html,omitzero"`
	// Items holds the values of a list, such as the names of a post's
	// tags, when the entry shows one.
	Items []EntryValue `json:"items,omitzero"`
	// Color is a theme colour name, such as "success".
	Color string `json:"color,omitzero"`
	Icon  string `json:"icon,omitzero"`
	URL   string `json:"url,omitzero"`
	// Tooltip is shown when the pointer rests on the value, such as the
	// exact time of a relative one.
	Tooltip string `json:"tooltip,omitzero"`
	// Copy is the text a copyable entry copies.
	Copy string `json:"copy,omitzero"`
}

// TextEntryProps are the props of an "entry.text" node.
type TextEntryProps struct {
	EntryProps `json:",inline"`
	Value      EntryValue `json:"value"`
	// Badge shows the value, or each item, as a coloured badge.
	Badge bool `json:"badge,omitzero"`
	// Bulleted shows a list as bullet points instead of one line.
	Bulleted bool `json:"bulleted,omitzero"`
}

// IconEntryProps are the props of an "entry.icon" node, also used by
// boolean entries. The value's text names it for screen readers.
type IconEntryProps struct {
	EntryProps `json:",inline"`
	Value      EntryValue `json:"value"`
	// Size is "sm", "md" or "lg".
	Size string `json:"size"`
}

// ImageEntryProps are the props of an "entry.image" node.
type ImageEntryProps struct {
	EntryProps `json:",inline"`
	Images     []EntryImage `json:"images"`
	Circular   bool         `json:"circular,omitzero"`
	// Stacked overlaps the images, as a row of avatars.
	Stacked bool `json:"stacked,omitzero"`
	// Size is the images' height in pixels.
	Size int `json:"size"`
	// More is how many images Limit left out.
	More int `json:"more,omitzero"`
}

// EntryImage is one image of an image entry.
type EntryImage struct {
	Src string `json:"src"`
	Alt string `json:"alt,omitzero"`
}

// ColorEntryProps are the props of an "entry.color" node. The value's text
// is a CSS colour.
type ColorEntryProps struct {
	EntryProps `json:",inline"`
	Value      EntryValue `json:"value"`
}

// KeyValueEntryProps are the props of an "entry.key-value" node.
type KeyValueEntryProps struct {
	EntryProps `json:",inline"`
	KeyLabel   string        `json:"keyLabel"`
	ValueLabel string        `json:"valueLabel"`
	Rows       []KeyValueRow `json:"rows"`
}

// KeyValueRow is one row of a key-value entry.
type KeyValueRow struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// RepeatableEntryProps are the props of an "entry.repeatable" node: a list
// in the record, such as a post's comments, with the entries of its
// template rendered once per item.
type RepeatableEntryProps struct {
	EntryProps `json:",inline"`
	// Items holds each item's rendered entries.
	Items [][]Node `json:"items"`
	// Columns is the grid of the items.
	Columns Grid `json:"columns"`
	// Contained puts each item in a card.
	Contained bool `json:"contained"`
}

// CustomEntryProps are the props of a custom entry: a "custom" node whose
// component is registered in the app's tungsten.tsx.
type CustomEntryProps struct {
	EntryProps `json:",inline"`
	// State is the entry's raw value from the record.
	State any `json:"state"`
	// Config is what the Go side passed with Props.
	Config any `json:"config,omitzero"`
}

// WidgetsProps are the props of a "widgets" node: a grid of widgets, on a
// dashboard or above or below a resource page. Its children are the
// widgets, placed by their spans.
type WidgetsProps struct {
	Columns Grid `json:"columns"`
}

// WidgetProps are the props every widget shares. A widget's data is in the
// data.widgets.<WidgetID> prop, except a table widget's, which is in
// data.tables.<WidgetID>.
type WidgetProps struct {
	WidgetID    string `json:"widgetId"`
	Heading     string `json:"heading,omitzero"`
	Description string `json:"description,omitzero"`
	// PollMS reloads the widget's data every PollMS milliseconds; 0 never.
	PollMS int `json:"pollMs,omitzero"`
	// Lazy means the data loads after the page, in the deferred group
	// "widget:<WidgetID>".
	Lazy bool `json:"lazy"`
}

// StatsWidgetProps are the props of a "widget.stats" node. Its data is a
// StatsData.
type StatsWidgetProps struct {
	WidgetProps `json:",inline"`
	// Columns is the number of stat cards per row on wide screens.
	Columns int `json:"columns"`
}

// StatsData is a stats widget's data.
type StatsData struct {
	Stats []Stat `json:"stats"`
}

// Stat is one stat card.
type Stat struct {
	Label string `json:"label"`
	// Value is formatted on the server, such as "1,204".
	Value           string `json:"value"`
	Description     string `json:"description,omitzero"`
	DescriptionIcon string `json:"descriptionIcon,omitzero"`
	Icon            string `json:"icon,omitzero"`
	// Color is a theme colour name, such as "success". It colours the
	// description and the sparkline.
	Color string `json:"color,omitzero"`
	// Chart holds the points of a sparkline.
	Chart []float64 `json:"chart,omitzero"`
	// URL makes the card a link.
	URL string `json:"url,omitzero"`
}

// ChartWidgetProps are the props of a "widget.chart" node. Its data is a
// ChartData.
type ChartWidgetProps struct {
	WidgetProps `json:",inline"`
	// ChartType is "line", "bar", "area", "pie", "doughnut", "radar" or
	// "scatter".
	ChartType string `json:"chartType"`
	// MaxHeight is the chart's height in pixels.
	MaxHeight int `json:"maxHeight"`
	// Filters are the options of the chart's filter select, if it has one.
	Filters []Option `json:"filters,omitzero"`
	// Filter is the chosen filter value, kept in the URL query
	// widgets[<id>][filter].
	Filter string `json:"filter,omitzero"`
}

// ChartData is a chart widget's data.
type ChartData struct {
	// Labels name the points along the x axis, or the slices of a pie.
	Labels   []string       `json:"labels"`
	Datasets []ChartDataset `json:"datasets"`
}

// ChartDataset is one series of a chart.
type ChartDataset struct {
	// Key names the series in the chart's rows and its colour variable.
	Key   string `json:"key"`
	Label string `json:"label"`
	// Data holds one value per label.
	Data []float64 `json:"data,omitzero"`
	// Points holds a scatter chart's points.
	Points []ChartPoint `json:"points,omitzero"`
	// Color is a theme colour name; by default series take the theme's
	// chart colours in turn.
	Color string `json:"color,omitzero"`
}

// ChartPoint is one point of a scatter chart.
type ChartPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// TableWidgetProps are the props of a "widget.table" node. Its child is
// the table node, whose rows are in data.tables.<WidgetID>.
type TableWidgetProps struct {
	WidgetProps `json:",inline"`
}

// CustomWidgetProps are the props of a custom widget: a "custom" node
// whose component is registered in the app's tungsten.tsx. Its data is
// whatever the Go side's Data returns.
type CustomWidgetProps struct {
	WidgetProps `json:",inline"`
	Config      any `json:"config,omitzero"`
}

// CustomLayoutProps are the props of a custom layout: a "custom" node whose
// component is registered in the app's tungsten.tsx. Its children are the
// components it holds, rendered.
type CustomLayoutProps struct {
	// Kind is "layout".
	Kind   string `json:"kind"`
	Config any    `json:"config,omitzero"`
}

// CustomPageProps are the props of a custom page's body: a "custom" node
// whose component is registered in the app's tungsten.tsx with the kind
// "page".
type CustomPageProps struct {
	// Kind is "page".
	Kind   string `json:"kind"`
	Config any    `json:"config,omitzero"`
	// Data is what the page's Data function returned.
	Data any `json:"data,omitzero"`
}
