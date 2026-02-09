package ui

import (
	"github.com/charmbracelet/huh"
	"github.com/ignacio/mquery/internal/domain"
)

func BuildConnectForm(uri *string) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("MongoDB URI").
				Description("Enter the connection string").
				Placeholder("mongodb://localhost:27017").
				Value(uri),
		),
	).WithTheme(Theme())
}

func BuildDBForm(databases []string, selected *string) *huh.Form {
	opts := make([]huh.Option[string], len(databases))
	for i, db := range databases {
		opts[i] = huh.NewOption(db, db)
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Database").
				Options(opts...).
				Value(selected),
		),
	).WithTheme(Theme())
}

func BuildCollectionForm(collections []string, selected *string) *huh.Form {
	opts := make([]huh.Option[string], len(collections))
	for i, c := range collections {
		opts[i] = huh.NewOption(c, c)
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Collection").
				Options(opts...).
				Value(selected),
		),
	).WithTheme(Theme())
}

func BuildIndexForm(indexes []domain.IndexMeta, selected *string) *huh.Form {
	opts := make([]huh.Option[string], len(indexes))
	for i, idx := range indexes {
		opts[i] = huh.NewOption(idx.Label, idx.Name)
	}

	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Index").
				Options(opts...).
				Value(selected),
		),
	).WithTheme(Theme())
}

func BuildQueryForm(idx domain.IndexMeta, fieldValues []domain.FieldDistinct, operators []string, values []string) *huh.Form {
	operatorOpts := []huh.Option[string]{
		huh.NewOption("= (equals)", "="),
		huh.NewOption("> (greater than)", ">"),
		huh.NewOption(">= (greater or equal)", ">="),
		huh.NewOption("< (less than)", "<"),
		huh.NewOption("<= (less or equal)", "<="),
		huh.NewOption("!= (not equal)", "!="),
		huh.NewOption("regex", "regex"),
		huh.NewOption("exists", "exists"),
		huh.NewOption("(skip)", "(skip)"),
	}

	var fields []huh.Field

	for i, key := range idx.Keys {
		opIdx := i
		valIdx := i

		fields = append(fields,
			huh.NewSelect[string]().
				Title(key.Key+" — operator").
				Options(operatorOpts...).
				Value(&operators[opIdx]),
		)

		var fd *domain.FieldDistinct
		for j := range fieldValues {
			if fieldValues[j].FieldName == key.Key {
				fd = &fieldValues[j]
				break
			}
		}

		if fd != nil && fd.LowCard && len(fd.Values) > 0 {
			valOpts := []huh.Option[string]{
				huh.NewOption("(any)", "(any)"),
			}
			for _, v := range fd.Values {
				valOpts = append(valOpts, huh.NewOption(v, v))
			}
			fields = append(fields,
				huh.NewSelect[string]().
					Title(key.Key+" — value").
					Options(valOpts...).
					Value(&values[valIdx]).
					Height(10),
			)
		} else {
			fields = append(fields,
				huh.NewInput().
					Title(key.Key+" — value").
					Placeholder("Enter value...").
					Value(&values[valIdx]),
			)
		}
	}

	return huh.NewForm(
		huh.NewGroup(fields...),
	).WithTheme(Theme())
}
