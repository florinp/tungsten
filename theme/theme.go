// Package theme holds a panel's colours.
package theme

// Color is a semantic colour name. The installed UI maps each name to the
// app's shadcn tokens.
type Color string

const (
	Primary Color = "primary"
	Gray    Color = "gray"
	Success Color = "success"
	Warning Color = "warning"
	Danger  Color = "danger"
	Info    Color = "info"
)
