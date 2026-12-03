// Package hook names the render hooks: slots in the panel's shell and pages
// where Go code places components (subsystems/plugins-and-extensibility.md).
//
//	panel.New[models.User]("admin").
//		RenderHook(hook.SidebarFooter, layout.Custom("app.version"))
//
// Hook nodes are rendered on the server for each request, so their
// conditions and authorization apply. The browser receives them in the
// shared tungsten.hooks prop, by name, and the registry's shell draws them
// with <HookSlot name="..."/> from @tungsten-admin/core.
package hook

import (
	"strings"
)

// Name names a slot. Its value is the key in tungsten.hooks.
type Name string

const (
	// BodyStart and BodyEnd are at the start and end of the shell, outside
	// the sidebar.
	BodyStart Name = "body.start"
	BodyEnd   Name = "body.end"
	// SidebarStart is in the sidebar's header, under the brand.
	SidebarStart Name = "sidebar.start"
	// SidebarNavStart and SidebarNavEnd are before and after the
	// navigation groups.
	SidebarNavStart Name = "sidebar.nav.start"
	SidebarNavEnd   Name = "sidebar.nav.end"
	// SidebarFooter is in the sidebar's footer, above the user menu.
	SidebarFooter Name = "sidebar.footer"
	// TopbarStart and TopbarEnd are in the header bar, before the
	// breadcrumbs and at its end.
	TopbarStart Name = "topbar.start"
	TopbarEnd   Name = "topbar.end"
	// UserMenuBefore and UserMenuAfter are the user menu's first and last
	// entries.
	UserMenuBefore Name = "user-menu.before"
	UserMenuAfter  Name = "user-menu.after"
	// ContentStart and ContentEnd are around the page: above its title and
	// below everything else.
	ContentStart Name = "content.start"
	ContentEnd   Name = "content.end"
	// PageHeaderActionsBefore and PageHeaderActionsAfter are beside the
	// page's header actions.
	PageHeaderActionsBefore Name = "page.header.actions.before"
	PageHeaderActionsAfter  Name = "page.header.actions.after"
	// PageHeaderWidgetsBefore is above the page's header widgets, and
	// PageFooterWidgetsAfter below its footer widgets.
	PageHeaderWidgetsBefore Name = "page.header.widgets.before"
	PageFooterWidgetsAfter  Name = "page.footer.widgets.after"
	// ListTableBefore and ListTableAfter are around a list page's table.
	ListTableBefore Name = "list.table.before"
	ListTableAfter  Name = "list.table.after"
	// TableToolbarStart and TableToolbarEnd are in every table's toolbar.
	TableToolbarStart Name = "table.toolbar.start"
	TableToolbarEnd   Name = "table.toolbar.end"
	// FormBefore and FormAfter are around the create and edit pages' form.
	FormBefore Name = "form.before"
	FormAfter  Name = "form.after"
	// ModalSchemaBefore and ModalSchemaAfter are around an action modal's
	// form or content.
	ModalSchemaBefore Name = "modal.schema.before"
	ModalSchemaAfter  Name = "modal.schema.after"
	// AuthLoginFormBefore and AuthLoginFormAfter are around the panel's
	// login form. They are the only hooks a guest sees.
	AuthLoginFormBefore Name = "auth.login.form.before"
	AuthLoginFormAfter  Name = "auth.login.form.after"
	// Footer is at the bottom of the main column.
	Footer Name = "footer"
)

// Names lists every slot, in the order the shell draws them.
var Names = []Name{
	BodyStart, SidebarStart, SidebarNavStart, SidebarNavEnd, SidebarFooter,
	UserMenuBefore, UserMenuAfter, TopbarStart, TopbarEnd, ContentStart,
	PageHeaderActionsBefore, PageHeaderActionsAfter, PageHeaderWidgetsBefore,
	ListTableBefore, TableToolbarStart, TableToolbarEnd, ListTableAfter,
	FormBefore, FormAfter, PageFooterWidgetsAfter, ContentEnd,
	ModalSchemaBefore, ModalSchemaAfter, AuthLoginFormBefore, AuthLoginFormAfter,
	Footer, BodyEnd,
}

// Known reports whether n is one of the slots.
func (n Name) Known() bool {
	for _, name := range Names {
		if name == n {
			return true
		}
	}

	return false
}

// Guest reports whether the slot shows to guests: only the login page's
// slots do.
func (n Name) Guest() bool { return strings.HasPrefix(string(n), "auth.") }

// Scope limits a hook to some pages.
type Scope struct {
	resource string
	page     string
	route    string
}

// ScopeResource shows a hook on the pages of the resource with slug only,
// such as "posts".
func ScopeResource(slug string) Scope { return Scope{resource: slug} }

// ScopePage shows a hook on pages of one kind only, such as
// "resource.edit", "dashboard" or "custom".
func ScopePage(kind string) Scope { return Scope{page: kind} }

// ScopeRoute shows a hook on the routes whose names match pattern only,
// such as "admin.posts.edit" or "admin.posts.*".
func ScopeRoute(pattern string) Scope { return Scope{route: pattern} }

// Page is what a scope is matched against: the request's page.
type Page struct {
	// Panel is the panel's ID.
	Panel string
	// Route is the route's name, such as "admin.posts.edit".
	Route string
	// Kind is the page kind, such as "resource.edit".
	Kind string
	// Resource is the resource's slug on a resource page.
	Resource string
	// RouteIs reports whether the route matches a pattern, as
	// web.Request.RouteIs does.
	RouteIs func(pattern string) bool
}

// Matches reports whether the scope includes p.
func (s Scope) Matches(p Page) bool {
	switch {
	case s.resource != "":
		return p.Resource == s.resource
	case s.page != "":
		return p.Kind == s.page
	case s.route != "":
		if p.RouteIs != nil {
			return p.RouteIs(s.route)
		}
		return p.Route == s.route
	}

	return true
}

// String describes the scope, for error messages.
func (s Scope) String() string {
	switch {
	case s.resource != "":
		return "resource " + s.resource
	case s.page != "":
		return "page kind " + s.page
	case s.route != "":
		return "route " + s.route
	}

	return "every page"
}
