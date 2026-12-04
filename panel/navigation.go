package panel

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	"go.laravel.com/web"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/resource"
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// NavGroup declares a navigation group: its place, icon and whether it
// folds. Resources and items join it by its label.
type NavGroup struct {
	label       lang.Text
	icon        icon.Icon
	collapsible bool
	collapsed   bool
}

// Group returns a navigation group labelled label.
func Group(label lang.Text) *NavGroup { return &NavGroup{label: label} }

// Icon sets the group's icon.
func (g *NavGroup) Icon(i icon.Icon) *NavGroup {
	g.icon = i

	return g
}

// Collapsible lets users fold the group away. The browser remembers each
// user's choice.
func (g *NavGroup) Collapsible() *NavGroup {
	g.collapsible = true

	return g
}

// Collapsed makes the group collapsible and folded until the user opens it.
func (g *NavGroup) Collapsed() *NavGroup {
	g.collapsible, g.collapsed = true, true

	return g
}

// NavItem is a custom navigation link, such as one to the app's own pages
// or to documentation.
type NavItem struct {
	label   lang.Text
	url     string
	icon    icon.Icon
	group   lang.Text
	sort    int
	newTab  bool
	active  []string
	visible func(ctx context.Context) bool
	badge   func(ctx context.Context) (resource.Badge, error)
}

// Item returns a navigation link labelled label to url.
func Item(label lang.Text, url string) *NavItem { return &NavItem{label: label, url: url} }

// Icon sets the item's icon.
func (i *NavItem) Icon(ic icon.Icon) *NavItem {
	i.icon = ic

	return i
}

// Group puts the item in the group labelled label.
func (i *NavItem) Group(label lang.Text) *NavItem {
	i.group = label

	return i
}

// Sort orders the item among its group's items and resources, lowest first.
func (i *NavItem) Sort(n int) *NavItem {
	i.sort = n

	return i
}

// NewTab opens the link in a new browser tab.
func (i *NavItem) NewTab() *NavItem {
	i.newTab = true

	return i
}

// ActiveOn marks the item active on routes whose names match patterns,
// such as "admin.reports.*".
func (i *NavItem) ActiveOn(patterns ...string) *NavItem {
	i.active = patterns

	return i
}

// VisibleWhen shows the item only when fn returns true.
func (i *NavItem) VisibleWhen(fn func(ctx context.Context) bool) *NavItem {
	i.visible = fn

	return i
}

// Badge shows the badge fn returns beside the item. It loads after the
// page. An empty Text hides it.
func (i *NavItem) Badge(fn func(ctx context.Context) (resource.Badge, error)) *NavItem {
	i.badge = fn

	return i
}

// MenuItem is an entry of the user menu.
type MenuItem struct {
	kind    wire.MenuItemKind
	label   lang.Text
	url     string
	icon    icon.Icon
	newTab  bool
	visible func(ctx context.Context) bool
}

// MenuLink returns a user menu link labelled label to url.
func MenuLink(label lang.Text, url string) *MenuItem {
	return &MenuItem{kind: wire.MenuLink, label: label, url: url}
}

// MenuSeparator returns a line between user menu entries.
func MenuSeparator() *MenuItem { return &MenuItem{kind: wire.MenuSeparator} }

// Icon sets the entry's icon.
func (m *MenuItem) Icon(i icon.Icon) *MenuItem {
	m.icon = i

	return m
}

// NewTab opens the link in a new browser tab.
func (m *MenuItem) NewTab() *MenuItem {
	m.newTab = true

	return m
}

// VisibleWhen shows the entry only when fn returns true.
func (m *MenuItem) VisibleWhen(fn func(ctx context.Context) bool) *MenuItem {
	m.visible = fn

	return m
}

// NavigationGroups declares the navigation's groups, in order. Groups that
// resources or items name but that are not declared follow them, in the
// order they first appear.
func (p *Panel[U]) NavigationGroups(groups ...*NavGroup) *Panel[U] {
	p.own.groups = append(p.own.groups, groups...)

	return p
}

// NavigationItems adds custom links to the navigation.
func (p *Panel[U]) NavigationItems(items ...*NavItem) *Panel[U] {
	p.own.items = append(p.own.items, items...)

	return p
}

// UserMenu adds entries to the user menu, between the profile link and the
// logout button.
func (p *Panel[U]) UserMenu(items ...*MenuItem) *Panel[U] {
	p.own.userMenu = append(p.own.userMenu, items...)

	return p
}

// NavigationUsing replaces or adjusts the built navigation: fn gets the
// groups the panel built for the request and returns the ones to show.
func (p *Panel[U]) NavigationUsing(fn func(ctx context.Context, groups []wire.NavGroup) []wire.NavGroup) *Panel[U] {
	p.navUsing = fn

	return p
}

// navigation builds the sidebar for r: the dashboard, then the resources
// the user may list and the custom items, by group and sort.
func (p *Panel[U]) navigation(r *web.Request) []wire.NavGroup {
	type entry struct {
		group lang.Text
		sort  int
		item  wire.NavItem
	}
	var entries []entry
	for _, res := range p.resources {
		c := res.Config()
		if c.Navigation.Hidden || !res.CanViewAny(r) {
			continue
		}
		entries = append(entries, entry{group: lang.Text(c.Navigation.Group), sort: c.Navigation.Sort, item: wire.NavItem{
			ID:     "resource." + c.Slug,
			Label:  string(cmp.Or(c.Navigation.Label, c.PluralLabel)),
			URL:    p.base(r) + "/" + c.Slug,
			Icon:   string(c.Navigation.Icon),
			Active: r.RouteIs(p.id + "." + c.Slug + ".*"),
			Badge:  res.HasNavigationBadge(),
		}})
	}
	for _, c := range p.pages {
		if c.nav.Hidden || c.allowed(r) != nil {
			continue
		}
		entries = append(entries, entry{group: c.nav.Group, sort: c.nav.Sort, item: wire.NavItem{
			ID:     "page." + c.slug,
			Label:  string(cmp.Or(c.nav.Label, c.title, lang.Text(schema.Headline(c.slug)))),
			URL:    p.pageURL(r, c),
			Icon:   string(c.nav.Icon),
			Active: r.RouteIs(p.id + ".pages." + c.slug + "*"),
		}})
	}
	for n, it := range p.items {
		if it.visible != nil && !it.visible(r) {
			continue
		}
		entries = append(entries, entry{group: it.group, sort: it.sort, item: wire.NavItem{
			ID:     "item." + strconv.Itoa(n),
			Label:  string(it.label),
			URL:    it.url,
			Icon:   string(it.icon),
			Active: len(it.active) > 0 && r.RouteIs(it.active...),
			NewTab: it.newTab,
			Badge:  it.badge != nil,
		}})
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(a.sort, b.sort) })

	groups := []wire.NavGroup{{Items: []wire.NavItem{{
		ID:     "dashboard",
		Label:  string(lang.Key("panel.dashboard")),
		URL:    p.base(r),
		Icon:   "layout-dashboard",
		Active: r.RouteIs(p.id + ".dashboard"),
	}}}}
	index := map[lang.Text]int{"": 0}
	for _, g := range p.groups {
		index[g.label] = len(groups)
		groups = append(groups, wire.NavGroup{Label: string(g.label), Icon: string(g.icon), Collapsible: g.collapsible, Collapsed: g.collapsed})
	}
	for _, e := range entries {
		i, ok := index[e.group]
		if !ok {
			i = len(groups)
			index[e.group] = i
			groups = append(groups, wire.NavGroup{Label: string(e.group)})
		}
		groups[i].Items = append(groups[i].Items, e.item)
	}
	groups = slices.DeleteFunc(groups, func(g wire.NavGroup) bool { return len(g.Items) == 0 })
	if p.navUsing != nil {
		groups = p.navUsing(r, groups)
	}

	return groups
}

// menu returns the user menu's custom entries for r.
func (p *Panel[U]) menu(r *web.Request) []wire.MenuItem {
	out := []wire.MenuItem{}
	for _, m := range p.userMenu {
		if m.visible != nil && !m.visible(r) {
			continue
		}
		out = append(out, wire.MenuItem{Kind: m.kind, Label: string(m.label), URL: m.url, Icon: string(m.icon), NewTab: m.newTab})
	}

	return out
}

func (p *Panel[U]) hasBadges() bool {
	for _, res := range p.resources {
		if res.HasNavigationBadge() {
			return true
		}
	}
	for _, it := range p.items {
		if it.badge != nil {
			return true
		}
	}

	return false
}

// badges returns the navigation badges the user may see, by item ID. A
// badge that fails is left out and reported, so one slow or broken count
// does not break the page.
func (p *Panel[U]) badges(r *web.Request) map[string]wire.Badge {
	out := map[string]wire.Badge{}
	add := func(id string, b resource.Badge, err error) {
		if err != nil {
			r.Report(err)
			return
		}
		if b.Text != "" {
			out[id] = wire.Badge{Text: b.Text, Color: string(b.Color), Tooltip: lang.Text(b.Tooltip).Resolve(r)}
		}
	}
	for _, res := range p.resources {
		if !res.HasNavigationBadge() || res.Config().Navigation.Hidden || !res.CanViewAny(r) {
			continue
		}
		b, _, err := res.NavigationBadge(r)
		add("resource."+res.Slug(), b, err)
	}
	for n, it := range p.items {
		if it.badge == nil || it.visible != nil && !it.visible(r) {
			continue
		}
		b, err := it.badge(r)
		add("item."+strconv.Itoa(n), b, err)
	}

	return out
}
