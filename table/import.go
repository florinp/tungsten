package table

import (
	"context"

	"github.com/florinp/tungsten/action"
	"github.com/florinp/tungsten/form"
	"github.com/florinp/tungsten/internal/csvfile"
	"github.com/florinp/tungsten/lang"
	"github.com/florinp/tungsten/schema"
)

// ImportDirectory is where an import's uploaded file is kept, on the app's
// default disk, until its jobs finish.
const ImportDirectory = "tungsten-imports"

// ImportColumnField is the name of the modal field that maps a file
// column to the import column named name.
func ImportColumnField(name string) string { return "column_" + name }

// importSchema is the import modal: the file, then a select per import
// column naming the file column that fills it. Picking a file guesses the
// mapping from the file's header row.
func importSchema(job *action.Job, env action.PageEnv) []schema.Component {
	cols := action.ImportColumns(context.Background(), job, env)
	headers := func(c schema.Context) ([]form.Option, error) {
		names, err := csvfile.StagedHeaders(c, "file", c.State["file"])
		if err != nil {
			return nil, err
		}
		options := make([]form.Option, 0, len(names))
		for _, h := range names {
			if h != "" {
				options = append(options, form.Option{Value: h, Label: lang.Text(h)})
			}
		}
		return options, nil
	}
	components := []schema.Component{
		form.FileUpload("file").
			Label(lang.Key("actions.import.file")).
			HelperText(lang.Key("actions.import.file-help")).
			AcceptedTypes("csv", "txt").
			Directory(ImportDirectory).
			Required().
			Live().
			AfterStateUpdated(func(c schema.Context, set schema.Setter) error {
				names, err := csvfile.StagedHeaders(c, "file", c.State["file"])
				if err != nil {
					return err
				}
				for _, col := range cols {
					set.Value(ImportColumnField(col.Name), col.GuessHeader(c, names))
				}
				return nil
			}),
	}
	for _, col := range cols {
		components = append(components, form.Select(ImportColumnField(col.Name)).
			Label(col.Label).
			Placeholder(lang.Key("actions.import.skip")).
			DependsOn("file").
			OptionsFrom(headers).
			VisibleWhen(form.Field("file").Filled()))
	}

	return components
}
