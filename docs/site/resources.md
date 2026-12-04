# Resources

A resource turns a model type into admin pages. You write a definition, a Go type with a `Form` and a `Table` method, and wrap it with `resource.New`:

```go
type CategoryResource struct{}

func (CategoryResource) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("name").Required().MaxLength(80),
		form.Textarea("description").Rows(3),
	)
}

func (CategoryResource) Table(t *table.Table[models.Category]) *table.Table[models.Category] {
	return t.Columns(
		t.Text("name").Sortable().Searchable(),
		t.Text("description").Limit(60),
	).DefaultSort("name")
}
```

```go
panel.New[models.User]("admin").Resources(resource.New[models.Category](CategoryResource{}))
```

The resource serves these routes under the panel, with the slug `categories`:

| Page | URL |
|---|---|
| List | `/admin/categories` |
| Create | `/admin/categories/create` |
| Edit | `/admin/categories/{key}/edit` |
| View | `/admin/categories/{key}`, only with an [infolist](./infolists.md) |

Definitions are built for each request, so their callbacks can close over anything. Everything else a resource does comes from optional methods on the definition, described below. See [Forms](./forms.md) and [Tables](./tables.md) for the two required ones.

## Configuration

`Configure` runs once, in `resource.New`:

```go
func (PostResource) Configure(c *resource.Config) {
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.FileText, Sort: 1}
	c.RecordTitle = "title"
}
```

| Field | Default |
|---|---|
| `Slug` | The kebab-case plural of the type name: `KitchenSink` is `kitchen-sinks`. |
| `Label`, `PluralLabel` | The type name in words: "Kitchen sink", "Kitchen sinks". |
| `RecordTitle` | The state key that titles a record in headings, such as `"title"`. Without it records are titled `#42`. |
| `Navigation` | `resource.Nav{Group, Icon, Sort, Label, Hidden}`. |
| `Simple` | `false`. See [Simple resources](#simple-resources). |
| `GlobalSearch`, `GlobalSearchLimit` | None, and 5. The attributes the panel's [global search](./panels.md#global-search) looks in. |

## Authorization

A `Can` method decides what the signed-in user may do. Return `nil` to allow, or an error such as `auth.Deny("...")` to refuse with 403:

```go
// Can keeps featured posts from being deleted: they are on the home page.
func (PostResource) Can(_ resource.Context, a resource.Ability, p *models.Post) error {
	if a == resource.Delete && p != nil && p.Featured {
		return auth.Deny("Unfeature the post before deleting it.")
	}

	return nil
}
```

The abilities are `ViewAny`, `View`, `Create`, `Update`, `Delete`, `DeleteAny` and `Reorder` (dragging the rows of a [reorderable table](./tables.md#reordering)), plus `Attach`, `Detach`, `Associate` and `Dissociate` for [relation managers](#relation-managers). The record is `nil` for `ViewAny` and `Create`. `resource.Context` embeds the request's context, so `auth.User[models.User](c)` returns the user, and it carries the `Operation`, `Panel` and `Page`.

`Can` is the one place a resource authorizes. Pages, actions, bulk actions and the navigation all ask it, and hidden actions are refused even when a request names them directly. An action denied with a message, such as the delete above, is shown disabled with the message as its tooltip, so the user knows why; one denied with `auth.Deny("")` is hidden. Either way the server refuses to run it.

**Authorization is allow-by-default.** A resource without `Can` lets every user the panel admits do everything. In debug mode the app logs a warning at startup that lists such resources. Call `StrictAuthorization()` on the panel to make a missing `Can` a startup error instead.

The panel's `Before` hook runs before every `Can`, such as for a super-admin:

```go
panel.New[models.User]("admin").
	Before(func(_ context.Context, u *models.User, _ resource.Ability) (allow, decided bool) {
		return true, u.IsSuperAdmin
	})
```

## Scoping the query

A `Query` method narrows every query the resource makes: the list, and the lookup of a record for its pages and actions. A record outside the scope is a 404.

```go
// Query keeps drafts out of the writers' panel.
func (PostResource) Query(_ context.Context, q *model.Builder[models.Post]) *model.Builder[models.Post] {
	return q.Where("status", "=", string(models.PostPublished))
}
```

## Records from elsewhere

A `Source` method gives the resource a data source other than its model's table, such as an HTTP API. See [Data sources](./data-sources.md).

## View pages

A resource with an `Infolist` method gets a view page, and its View action opens it. See [Infolists](./infolists.md).

## Simple resources

A simple resource has a list page only. Create, edit and view open in modals over the list:

```go
func (CategoryResource) Configure(c *resource.Config) {
	c.Simple = true
	c.Navigation = resource.Nav{Group: "Content", Icon: icon.Tag, Sort: 2}
	c.PluralLabel = "Categories"
	c.RecordTitle = "name"
}
```

## Header actions

By default the list page has Create, the edit page has Delete (then View when there is a view page, so View sits where Edit was on the view page), and the view page has Edit. A `HeaderActions` method replaces them per page:

```go
func (PostResource) HeaderActions(page resource.PageKind, a *action.Factory[models.Post]) []action.Any {
	switch page {
	case resource.ListPage:
		return []action.Any{
			a.CreateAction(),
			a.PageAction("announce").
				Schema(form.TextInput("message").Required()).
				Handle(func(c action.Context) error {
					c.Notify(notify.Success(lang.Text("Announced: " + c.Data.String("message"))))
					return nil
				}),
		}
	case resource.EditPage:
		return []action.Any{
			a.DeleteAction(),
			a.Action("feature").RequiresConfirmation().
				VisibleUsing(func(p models.Post) bool { return !p.Featured }).
				Handle(func(c action.Context, p *models.Post) error {
					return model.Update(c, p, db.Values{"featured": true})
				}),
		}
	}

	return nil
}
```

The page kinds are `ListPage`, `CreatePage`, `EditPage` and `ViewPage`. Record actions (`a.Action`) are allowed on the edit and view pages only, where they act on the page's record. See [Actions](./actions.md).

## Navigation badges

A `NavigationBadge` method shows a badge beside the resource in the sidebar. It loads after the page, so a slow count does not hold the page up. An empty `Text` hides it.

```go
func (PostResource) NavigationBadge(ctx context.Context) (resource.Badge, error) {
	drafts, err := model.Query[models.Post]().Where("status", "=", string(models.PostDraft)).Count(ctx)
	if err != nil || drafts == 0 {
		return resource.Badge{}, err
	}

	return resource.Badge{Text: strconv.Itoa(drafts), Color: theme.Warning, Tooltip: "Drafts"}, nil
}
```

## Widgets on resource pages

`HeaderWidgets` and `FooterWidgets` place widgets above and below the list, edit and view pages. See [Widgets](./widgets.md#resource-page-widgets).

## Relation managers

A relation manager is a table of a record's related records, in a tab under its edit form. On the view page it is read-only. It works for `has_many` and `belongs_to_many` relationships.

```go
func (PostResource) Relations() []resource.Relation {
	return []resource.Relation{
		resource.Manage[models.Post, models.Comment]("comments", CommentsRelation{}),
		resource.Manage[models.Post, models.Tag]("tags", TagsRelation{}),
	}
}

type CommentsRelation struct{}

func (CommentsRelation) ConfigureRelation(c *resource.RelationConfig) { c.RecordTitle = "author" }

func (CommentsRelation) Form(s *schema.Schema) *schema.Schema {
	return s.Components(
		form.TextInput("author").Required().MaxLength(100),
		form.Toggle("approved"),
		form.Textarea("body").Required(),
	)
}

func (CommentsRelation) Table(t *table.Table[models.Comment]) *table.Table[models.Comment] {
	return t.Columns(
		t.Text("author").Searchable().Sortable(),
		t.Text("body").Limit(80).Searchable(),
		t.Boolean("approved").Alignment(table.AlignCenter),
	).DefaultSort("position")
}
```

A table that declares no actions of a kind gets the defaults for its relationship:

| Relationship | Header | Row | Bulk |
|---|---|---|---|
| `has_many` | Create, Associate | Edit, Dissociate, Delete | Dissociate, Delete |
| `belongs_to_many` | Create, Attach | Edit, Detach | Detach |

Associate and Dissociate need a nullable foreign key and are left out without one. A relation definition may also have `Can`, asked for every ability including `Attach` and `Detach`, and `Query`. When `Can` denies `ViewAny`, the tab is hidden and every request for the manager's actions is refused. `Query` adds its conditions in parentheses, so an `OrWhere` in it can't reach another record's related records. `RelationConfig` sets `Label`, `RecordLabel` and `RecordTitle`.
