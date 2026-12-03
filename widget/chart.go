package widget

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"

	"go.laravel.com/inertia"

	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// ChartType is the kind of chart a chart widget draws.
type ChartType string

// Chart types (S4). Polar area and bubble charts are not supported.
const (
	Line     ChartType = "line"
	Bar      ChartType = "bar"
	Area     ChartType = "area"
	Pie      ChartType = "pie"
	Doughnut ChartType = "doughnut"
	Radar    ChartType = "radar"
	Scatter  ChartType = "scatter"
)

var chartTypes = []ChartType{Line, Bar, Area, Pie, Doughnut, Radar, Scatter}

// ChartWidget is a chart of one or more series.
type ChartWidget struct {
	Base[*ChartWidget]
	kind      ChartType
	maxHeight int
	data      func(c Context) (ChartData, error)
	filter    []form.Option
}

// ChartData is a chart's data.
type ChartData struct {
	// Labels name the points along the x axis, or the slices of a pie or
	// doughnut. Scatter charts have none.
	Labels   []string
	Datasets []Dataset
}

// Dataset is one series of a chart. A pie or doughnut draws its first
// series only.
type Dataset struct {
	// Key names the series, such as "posts": letters, digits and
	// underscores.
	Key   string
	Label lang.Text
	// Data holds one value per label.
	Data []float64
	// Points holds a scatter chart's points.
	Points []Point
	// Color is the series' colour; by default series take the theme's
	// chart colours in turn.
	Color theme.Color
}

// Point is one point of a scatter chart.
type Point struct{ X, Y float64 }

// Chart returns a line chart widget with ID id; Type changes the kind.
func Chart(id string) *ChartWidget {
	w := &ChartWidget{kind: Line, maxHeight: 280}
	w.Base = newBase(w, id, 1)

	return w
}

// Type sets the kind of chart: Line, Bar, Area, Pie, Doughnut, Radar or
// Scatter.
func (w *ChartWidget) Type(t ChartType) *ChartWidget {
	w.kind = t

	return w
}

// Data sets the function that computes the chart's data, each time the
// widget loads.
func (w *ChartWidget) Data(fn func(c Context) (ChartData, error)) *ChartWidget {
	w.data = fn

	return w
}

// Filter gives the chart a select in its header, with options. The chosen
// value reaches Data as c.Filter; the first option is the default. The
// value travels in the URL query widgets[<id>][filter], and one that is not
// an option is replaced by the default.
func (w *ChartWidget) Filter(options ...form.Option) *ChartWidget {
	w.filter = options

	return w
}

// filterValue returns the chosen filter value in query, or the default.
func (w *ChartWidget) filterValue(query url.Values, id string) string {
	if len(w.filter) == 0 {
		return ""
	}
	value := query.Get("widgets[" + id + "][filter]")
	if slices.ContainsFunc(w.filter, func(o form.Option) bool { return o.Value == value && !o.Disabled }) {
		return value
	}

	return w.filter[0].Value
}

// MaxHeight sets the chart's height in pixels; the default is 280.
func (w *ChartWidget) MaxHeight(px int) *ChartWidget {
	w.maxHeight = px

	return w
}

func (w *ChartWidget) check() error {
	var errs []error
	if w.data == nil {
		errs = append(errs, errors.New("a chart widget needs Data"))
	}
	if !slices.Contains(chartTypes, w.kind) {
		errs = append(errs, fmt.Errorf("unknown chart type %q", w.kind))
	}
	seen := map[string]bool{}
	for _, o := range w.filter {
		if o.Value == "" || seen[o.Value] {
			errs = append(errs, fmt.Errorf("the filter option %q is empty or listed twice", o.Value))
		}
		seen[o.Value] = true
	}

	return errors.Join(errs...)
}

func (w *ChartWidget) render(c Context, query url.Values, s *settings) (wire.Node, inertia.Props, error) {
	c.Filter = w.filterValue(query, s.id)
	props := wire.ChartWidgetProps{WidgetProps: s.props(), ChartType: string(w.kind), MaxHeight: w.maxHeight, Filter: c.Filter}
	for _, o := range w.filter {
		props.Filters = append(props.Filters, wire.Option{Value: o.Value, Label: string(o.Label), Disabled: o.Disabled})
	}
	node := s.node("widget.chart", props)
	data := s.data(func(ctx context.Context) (any, error) {
		cd, err := w.data(c.with(ctx))
		if err != nil {
			return nil, err
		}
		out := wire.ChartData{Labels: cd.Labels, Datasets: make([]wire.ChartDataset, len(cd.Datasets))}
		if out.Labels == nil {
			out.Labels = []string{}
		}
		for i, d := range cd.Datasets {
			if !validID.MatchString(d.Key) {
				return nil, fmt.Errorf("dataset key %q must be lowercase letters, digits and underscores", d.Key)
			}
			label := d.Label
			if label == "" {
				label = lang.Text(d.Key)
			}
			ds := wire.ChartDataset{Key: d.Key, Label: string(label), Data: d.Data, Color: string(d.Color)}
			for _, p := range d.Points {
				ds.Points = append(ds.Points, wire.ChartPoint{X: p.X, Y: p.Y})
			}
			out.Datasets[i] = ds
		}
		return lang.Localize(ctx, out), nil
	})

	return node, inertia.Props{"data.widgets." + s.id: data}, nil
}
