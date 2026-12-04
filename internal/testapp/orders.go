package testapp

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/panel"
	"github.com/florinp/tungsten/resource"
	tschema "github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/table"
)

// Order has one of each M12 table feature: a query builder filter,
// grouping, summaries and an order column to drag rows by.
type Order struct {
	ID       int64       `json:"id"`
	Number   string      `json:"number"`
	Customer string      `json:"customer"`
	Status   string      `json:"status"`
	Total    float64     `json:"total"`
	Paid     bool        `json:"paid"`
	Position int         `json:"position"`
	OwnerID  *int64      `json:"owner_id"`
	Owner    *User       `json:"owner,omitzero" model:"belongs_to"`
	Lines    []OrderLine `json:"lines,omitzero" model:"has_many"`
	PlacedAt time.Time   `json:"placed_at"`
	// CreatedAt and UpdatedAt are set by the model.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrderLine is one line of an order.
type OrderLine struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	Product   string    `json:"product"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrdersMigration creates the orders and order_lines tables.
var OrdersMigration = db.Migration{Name: "0009_create_orders_table", Run: func(ctx context.Context) error {
	err := schema.Create(ctx, "orders", func(t *schema.Blueprint) {
		t.ID()
		t.String("number")
		t.String("customer").Default("")
		t.String("status").Default("new")
		t.Decimal("total", 10, 2).Default(0)
		t.Boolean("paid").Default(false)
		t.Integer("position").Default(0)
		t.ForeignID("owner_id").Nullable()
		t.Timestamp("placed_at")
		t.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "order_lines", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("order_id")
		t.String("product")
		t.Timestamps()
	})
}}

// Orders makes new orders placed today.
var Orders = factory.New(func(fake *factory.Faker) Order {
	return Order{
		Number:   "A-" + strconv.Itoa(fake.Number(1000, 9999)),
		Customer: fake.Name(),
		Status:   "new",
		PlacedAt: time.Now().UTC().Truncate(time.Second),
	}
})

// NoReorderEmail is the address of a user the orders resource refuses the
// Reorder ability.
const NoReorderEmail = "no-reorder@example.com"

// OrdersPanel is a panel with orders, global search over them, and a
// resource with global search the user may not list.
func OrdersPanel() *panel.Panel[User] {
	return panel.New[User]("admin").
		UseAppLogin("login").
		GlobalSearch().
		Resources(resource.New[Order](OrderResource{}), resource.New[Category](HiddenCategories{}))
}

var orderStatuses = []form.Option{{Value: "new", Label: "New"}, {Value: "shipped", Label: "Shipped"}, {Value: "cancelled", Label: "Cancelled"}}

// OrderResource lists orders.
type OrderResource struct{}

func (OrderResource) Configure(c *resource.Config) {
	c.RecordTitle = "number"
	c.GlobalSearch = []string{"number", "customer", "owner.name"}
	c.GlobalSearchLimit = 3
}

func (OrderResource) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("number").Required(), form.TextInput("customer"))
}

func (OrderResource) Table(t *table.Table[Order]) *table.Table[Order] {
	return t.
		Columns(
			t.Text("number").Searchable().Sortable(),
			t.Text("customer"),
			t.Badge("status"),
			t.Text("total").Summarize(table.Sum(), table.Average(), table.Range(), table.Count()),
			t.DateTime("placed_at"),
		).
		Filters(
			t.QueryBuilderFilter("query").Constraints(
				table.TextConstraint("number").Nullable(),
				table.TextConstraint("owner.name").Label("Owner"),
				table.NumberConstraint("total"),
				table.DateConstraint("placed_at"),
				table.BooleanConstraint("paid"),
				table.SelectConstraint("status").Options(orderStatuses...).Multiple(),
				table.RelationshipConstraint("lines").RelatedBy("product").Options(
					form.Option{Value: "Widget", Label: "Widget"}, form.Option{Value: "Gadget", Label: "Gadget"},
				),
			),
		).
		Tabs(t.Tab("all", "All"), t.Tab("open", "Open").Query(func(_ table.Context, q *model.Builder[Order]) *model.Builder[Order] {
			return q.Where("status", "!=", "cancelled")
		})).
		Groups(
			t.Group("status").DescriptionUsing(func(o Order) string { return "Orders that are " + o.Status }),
			t.Group("placed_at").Date(),
			t.Group("paid"),
		).
		Reorderable("position").
		PerPageOptions(5, 10, 25)
}

func (OrderResource) GlobalSearchDetails(_ resource.Context, o Order) []resource.Detail {
	return []resource.Detail{{Label: "Customer", Value: o.Customer}, {Label: "Total", Value: fmt.Sprintf("%.2f", o.Total)}}
}

func (OrderResource) Can(c resource.Context, a resource.Ability, _ *Order) error {
	if u := auth.User[User](c); a == resource.Reorder && u != nil && u.Email == NoReorderEmail {
		return auth.Deny("")
	}

	return nil
}

// HiddenCategories takes part in the global search, but no one may list
// it.
type HiddenCategories struct{}

func (HiddenCategories) Configure(c *resource.Config) {
	c.Slug = "hidden-categories"
	c.RecordTitle = "name"
	c.GlobalSearch = []string{"name"}
}

func (HiddenCategories) Form(s *tschema.Schema) *tschema.Schema {
	return s.Components(form.TextInput("name"))
}

func (HiddenCategories) Table(t *table.Table[Category]) *table.Table[Category] {
	return t.Columns(t.Text("name"))
}

func (HiddenCategories) Can(resource.Context, resource.Ability, *Category) error {
	return auth.Deny("")
}
