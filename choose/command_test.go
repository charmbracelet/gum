package choose

import (
	"slices"
	"testing"
)

func TestItemsKeepValuesWithRepeatedLabels(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ordered bool
		want    []item
	}{
		{"input order", false, []item{
			{text: "Build", value: "first"},
			{text: "Archive", value: "path:to:file"},
			{text: "Build", value: "second"},
		}},
		{"ordered", true, []item{
			{text: "Archive", value: "path:to:file"},
			{text: "Build", value: "first"},
			{text: "Build", value: "second"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := Options{
				Options:        []string{"Build:first", "Archive:path:to:file", "Build:second"},
				LabelDelimiter: ":",
				Ordered:        tc.ordered,
			}
			got, err := o.items()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestItemsWithoutDelimiter(t *testing.T) {
	o := Options{Options: []string{"Build:debug"}}
	items, err := o.items()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(items, []item{{text: "Build:debug", value: "Build:debug"}}) {
		t.Errorf("expected the original option as both label and value, got %v", items)
	}

	o.LabelDelimiter = "|"
	if _, err := o.items(); err == nil {
		t.Error("expected an error for a missing delimiter")
	}
}
