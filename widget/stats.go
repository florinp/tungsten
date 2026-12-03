package widget

import (
	"context"
	"errors"
	"net/url"

	"go.laravel.com/inertia"

	"github.com/florinp/tungsten/icon"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/theme"
	"github.com/florinp/tungsten/wire"
)

// StatsWidget is a row of stat cards: a number each, with a description,
// a colour and a sparkline.
type StatsWidget struct {
	Base[*StatsWidget]
	columns int
	stats   func(c Context) ([]Stat, error)
}

// Stat is one stat card.
type Stat struct {
	Label lang.Text
	// Value is shown as given: format numbers on the server, such as with
	// number.Format.
	Value           string
	Description     lang.Text
	DescriptionIcon icon.Icon
	Icon            icon.Icon
	// Color colours the description and the sparkline, such as
	// theme.Success.
	Color theme.Color
	// Chart holds the points of a sparkline.
	Chart []float64
	// URL makes the card a link.
	URL string
}

// Stats returns a stats widget with ID id. It spans every column, with
// three cards a row.
func Stats(id string) *StatsWidget {
	w := &StatsWidget{columns: 3}
	w.Base = newBase(w, id, Full)

	return w
}

// Stats sets the function that computes the cards, each time the widget
// loads.
func (w *StatsWidget) Stats(fn func(c Context) ([]Stat, error)) *StatsWidget {
	w.stats = fn

	return w
}

// Columns sets the number of cards per row on wide screens.
func (w *StatsWidget) Columns(n int) *StatsWidget {
	w.columns = n

	return w
}

func (w *StatsWidget) check() error {
	if w.stats == nil {
		return errors.New("a stats widget needs Stats")
	}

	return nil
}

func (w *StatsWidget) render(c Context, _ url.Values, s *settings) (wire.Node, inertia.Props, error) {
	node := s.node("widget.stats", wire.StatsWidgetProps{WidgetProps: s.props(), Columns: max(w.columns, 1)})
	data := s.data(func(ctx context.Context) (any, error) {
		stats, err := w.stats(c.with(ctx))
		if err != nil {
			return nil, err
		}
		out := wire.StatsData{Stats: make([]wire.Stat, len(stats))}
		for i, st := range stats {
			out.Stats[i] = wire.Stat{
				Label:           string(st.Label),
				Value:           st.Value,
				Description:     string(st.Description),
				DescriptionIcon: string(st.DescriptionIcon),
				Icon:            string(st.Icon),
				Color:           string(st.Color),
				Chart:           st.Chart,
				URL:             st.URL,
			}
		}
		return lang.Localize(ctx, out), nil
	})

	return node, inertia.Props{"data.widgets." + s.id: data}, nil
}
