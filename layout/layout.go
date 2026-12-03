// Package layout holds the components that arrange other components:
// sections, grids, groups, fieldsets, tabs and wizards. Layouts add no
// segment to their fields' state paths (subsystems/schemas.md).
package layout

import (
	"github.com/florinp/tungsten/schema"
	"github.com/florinp/tungsten/wire"
)

// children renders components inside the layout with id.
func children(c schema.Context, at schema.Location, id string, components []schema.Component) ([]wire.Node, error) {
	return schema.RenderAll(c, at.Inside(id), components)
}

// columns returns the grid of n columns: one column on small screens, n
// from the md breakpoint.
func columns(n int) schema.Grid {
	if n <= 1 {
		return schema.Grid{Default: 1}
	}

	return schema.Grid{Default: 1, MD: n}
}
