// Package wire holds the JSON shapes the panel sends to the browser (ADR-001).
//
// These types are the source of truth for @tungsten-admin/core's TypeScript
// types: `go generate ./wire` runs internal/cmd/tsgen, which writes
// packages/core/src/wire.gen.ts from this package's source.
package wire

//go:generate go run ../internal/cmd/tsgen -out ../packages/core/src/wire.gen.ts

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
	// Path is a field's state path, such as "title".
	Path     string            `json:"path,omitzero"`
	Props    any               `json:"props"`
	Children []Node            `json:"children,omitzero"`
	Slots    map[string][]Node `json:"slots,omitzero"`
}

// Page is the structure of one panel page. Its data travels separately in
// the data.* props.
type Page struct {
	// Kind is the page kind: "resource.list", "resource.create" or
	// "resource.edit".
	Kind        string  `json:"kind"`
	Title       string  `json:"title"`
	Breadcrumbs []Crumb `json:"breadcrumbs"`
	// Actions are the page's header actions.
	Actions []Node `json:"actions"`
	Body    []Node `json:"body"`
	// Route is the name of the route the page was rendered for.
	Route string `json:"route"`
	// RecordKey is the key of the page's record on edit pages.
	RecordKey string `json:"recordKey,omitzero"`
	// Operation is the schema operation: "create" or "edit".
	Operation string `json:"operation,omitzero"`
	// Signature binds endpoint calls made from this page to it.
	Signature string `json:"signature"`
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
	User       *User      `json:"user"`
}

// Panel identifies the panel a page belongs to.
type Panel struct {
	ID    string `json:"id"`
	Path  string `json:"path"`
	Brand string `json:"brand"`
}

// NavGroup is a labelled group of navigation items. The first group may have
// no label.
type NavGroup struct {
	Label string    `json:"label,omitzero"`
	Items []NavItem `json:"items"`
}

// NavItem is one link in the sidebar.
type NavItem struct {
	Label  string `json:"label"`
	URL    string `json:"url"`
	Icon   string `json:"icon,omitzero"`
	Active bool   `json:"active"`
}

// User is the signed-in user as the shell shows it.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitzero"`
}

// Notification is a flash notification, shown as a toast.
type Notification struct {
	// Status is "success", "info", "warning" or "danger".
	Status Status `json:"status"`
	Title  string `json:"title"`
	Body   string `json:"body,omitzero"`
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
}

// SectionProps are the props of a "layout.section" node.
type SectionProps struct {
	Heading     string `json:"heading,omitzero"`
	Description string `json:"description,omitzero"`
	// Columns is the number of grid columns for the section's children.
	Columns int `json:"columns"`
}

// FieldProps are the props every field shares.
type FieldProps struct {
	Label      string `json:"label"`
	HelperText string `json:"helperText,omitzero"`
	Required   bool   `json:"required"`
	// ColumnSpan is the number of grid columns the field spans; 0 spans all.
	ColumnSpan int `json:"columnSpan"`
}

// TextInputProps are the props of a "field.text-input" node.
type TextInputProps struct {
	FieldProps `json:",inline"`
	// InputType is the HTML input type: "text", "email", "url", "tel" or
	// "password".
	InputType   string `json:"inputType"`
	Placeholder string `json:"placeholder,omitzero"`
	MaxLength   int    `json:"maxLength,omitzero"`
	MinLength   int    `json:"minLength,omitzero"`
}

// TextareaProps are the props of a "field.textarea" node.
type TextareaProps struct {
	FieldProps  `json:",inline"`
	Placeholder string `json:"placeholder,omitzero"`
	Rows        int    `json:"rows"`
	MaxLength   int    `json:"maxLength,omitzero"`
}

// SelectProps are the props of a "field.select" node.
type SelectProps struct {
	FieldProps  `json:",inline"`
	Placeholder string   `json:"placeholder,omitzero"`
	Options     []Option `json:"options"`
}

// Option is one choice of a select field or filter.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ToggleProps are the props of a "field.toggle" node.
type ToggleProps struct {
	FieldProps `json:",inline"`
}

// TableProps are the props of a "table" node. Its children are the columns,
// and its "recordActions" slot holds the row actions.
type TableProps struct {
	// TableID names the table's data prop: data.tables.<TableID>.
	TableID        string `json:"tableId"`
	PerPageOptions []int  `json:"perPageOptions"`
	EmptyHeading   string `json:"emptyHeading"`
}

// TextColumnProps are the props of a "column.text" node.
type TextColumnProps struct {
	// Name is the column's key in each row's cells.
	Name     string `json:"name"`
	Label    string `json:"label"`
	Sortable bool   `json:"sortable"`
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
}

// TableData is the data.tables.<id> prop: one page of rows and the state
// that produced it.
type TableData struct {
	Rows  []Row      `json:"rows"`
	Meta  TableMeta  `json:"meta"`
	State TableState `json:"state"`
}

// Row is one record in a table, already formatted on the server.
type Row struct {
	Key   string          `json:"key"`
	Cells map[string]Cell `json:"cells"`
	// Actions holds the row's visible record actions by action name.
	Actions map[string]RowAction `json:"actions"`
}

// Cell is one formatted table cell.
type Cell struct {
	Text string `json:"text"`
}

// RowAction is a record action's state for one row.
type RowAction struct {
	Disabled bool `json:"disabled"`
	// URL is set for URL actions, such as the edit link.
	URL string `json:"url,omitzero"`
}

// TableMeta describes the page of rows.
type TableMeta struct {
	Page     int `json:"page"`
	PerPage  int `json:"perPage"`
	Total    int `json:"total"`
	LastPage int `json:"lastPage"`
	// From and To are the 1-based positions of the first and last rows, or 0
	// on an empty page.
	From int `json:"from"`
	To   int `json:"to"`
}

// TableState is the table's query-string state.
type TableState struct {
	// Sort is the sorted column, prefixed with "-" when descending, or empty.
	Sort    string `json:"sort"`
	Page    int    `json:"page"`
	PerPage int    `json:"perPage"`
}

// ActionRun is the body the browser posts to /{panel}/-/actions/run.
type ActionRun struct {
	// Route, PageKey and Signature identify the page the action is on.
	Route     string `json:"route"`
	PageKey   string `json:"pageKey"`
	Signature string `json:"signature"`
	// Action is the action's node ID, such as "table.main.record.delete".
	Action string `json:"action"`
	// RecordKey is the key of the row the action runs on.
	RecordKey string         `json:"recordKey"`
	Data      map[string]any `json:"data"`
}
