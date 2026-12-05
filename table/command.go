package table

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/stdin"
	"charm.land/gum/v2/internal/timeout"
	"charm.land/gum/v2/internal/tty"
	"charm.land/gum/v2/style"
	"charm.land/lipgloss/v2"
	ltable "charm.land/lipgloss/v2/table"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func parseRawLines(r io.Reader, separator rune, fieldsPerRecord int) ([][]string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("unable to read input: %w", err)
	}
	content := strings.TrimSuffix(string(raw), "\n")
	content = strings.TrimSuffix(content, "\r")
	if content == "" {
		return nil, nil
	}

	sep := string(separator)
	lines := strings.Split(content, "\n")
	records := make([][]string, 0, len(lines))
	expected := fieldsPerRecord

	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		fields := strings.Split(line, sep)
		if expected == 0 {
			expected = len(fields)
		}
		if expected > 0 && len(fields) != expected {
			return nil, fmt.Errorf("wrong number of fields")
		}
		records = append(records, fields)
	}
	return records, nil
}

func parseTableInput(input io.Reader, o Options, separator rune) ([]string, [][]string, error) {
	transformer := unicode.BOMOverride(encoding.Nop.NewDecoder())
	decoded := transform.NewReader(input, transformer)

	if o.NoQuotes {
		if len(o.Columns) == 0 {
			records, err := parseRawLines(decoded, separator, o.FieldsPerRecord)
			if err != nil {
				return nil, nil, fmt.Errorf("invalid data provided")
			}
			if len(records) == 0 {
				return nil, nil, fmt.Errorf("unable to parse columns")
			}
			return records[0], records[1:], nil
		}
		data, err := parseRawLines(decoded, separator, o.FieldsPerRecord)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid data provided")
		}
		return o.Columns, data, nil
	}

	reader := csv.NewReader(decoded)
	reader.LazyQuotes = o.LazyQuotes
	reader.FieldsPerRecord = o.FieldsPerRecord
	reader.Comma = separator

	var columnNames []string
	var err error
	// If no columns are provided we'll use the first row of the CSV as the
	// column names.
	if len(o.Columns) <= 0 {
		columnNames, err = reader.Read()
		if err != nil {
			return nil, nil, fmt.Errorf("unable to parse columns")
		}
	} else {
		columnNames = o.Columns
	}

	data, err := reader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("invalid data provided")
	}
	return columnNames, data, nil
}

func writeSelectedRow(w io.Writer, selected []string, returnColumn int, separator rune, noQuotes bool) error {
	target := selected
	if returnColumn > 0 && returnColumn <= len(selected) {
		target = []string{selected[returnColumn-1]}
	}

	if noQuotes {
		if _, err := io.WriteString(w, strings.Join(target, string(separator))+"\n"); err != nil {
			return fmt.Errorf("failed to write selected row: %w", err)
		}
		return nil
	}

	writer := csv.NewWriter(w)
	writer.Comma = separator
	if err := writer.Write(target); err != nil {
		if returnColumn > 0 && returnColumn <= len(selected) {
			return fmt.Errorf("failed to write col %d of selected row: %w", returnColumn, err)
		}
		return fmt.Errorf("failed to write selected row: %w", err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("failed to flush selected row: %w", err)
	}
	return nil
}

// Run provides a shell script interface for rendering tabular data (CSV).
func (o Options) Run() error {
	var input *os.File
	if o.File != "" {
		var err error
		input, err = os.Open(o.File)
		if err != nil {
			return fmt.Errorf("could not render file: %w", err)
		}
	} else {
		if stdin.IsEmpty() {
			return fmt.Errorf("no data provided")
		}
		input = os.Stdin
	}
	defer input.Close() //nolint: errcheck

	separatorRunes := []rune(o.Separator)
	if len(separatorRunes) != 1 {
		return fmt.Errorf("separator must be single character")
	}

	columnNames, data, err := parseTableInput(input, o, separatorRunes[0])
	if err != nil {
		return err
	}
	columns := make([]table.Column, 0, len(columnNames))

	for i, title := range columnNames {
		width := lipgloss.Width(title)
		if len(o.Widths) > i {
			width = o.Widths[i]
		}
		columns = append(columns, table.Column{
			Title: title,
			Width: width,
		})
	}

	defaultStyles := table.DefaultStyles()
	top, right, bottom, left := style.ParsePadding(o.Padding)

	styles := table.Styles{
		Cell:     defaultStyles.Cell.Inherit(o.CellStyle.ToLipgloss()),
		Header:   defaultStyles.Header.Inherit(o.HeaderStyle.ToLipgloss()),
		Selected: o.SelectedStyle.ToLipgloss(),
	}

	rows := make([]table.Row, 0, len(data))
	for row := range data {
		if len(data[row]) > len(columns) {
			return fmt.Errorf("invalid number of columns")
		}

		// fixes the data in case we have more columns than rows:
		for len(data[row]) < len(columns) {
			data[row] = append(data[row], "")
		}

		for i, col := range data[row] {
			if len(o.Widths) == 0 {
				width := lipgloss.Width(col)
				if width > columns[i].Width {
					columns[i].Width = width
				}
			}
		}

		rows = append(rows, table.Row(data[row]))
	}

	if o.Print {
		table := ltable.New().
			Headers(columnNames...).
			Rows(data...).
			BorderStyle(o.BorderStyle.ToLipgloss()).
			Border(style.Border[o.Border]).
			StyleFunc(func(row, _ int) lipgloss.Style {
				if row == 0 {
					return styles.Header
				}
				return styles.Cell
			})

		tty.Println(table.Render())
		return nil
	}

	opts := []table.Option{
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithRows(rows),
		table.WithStyles(styles),
	}
	if o.Height > 0 {
		opts = append(opts, table.WithHeight(o.Height-top-bottom))
	}

	table := table.New(opts...)

	ctx, cancel := timeout.Context(o.Timeout)
	defer cancel()

	m := model{
		table:     table,
		showHelp:  o.ShowHelp,
		hideCount: o.HideCount,
		help:      help.New(),
		keymap:    defaultKeymap(),
		padding:   []int{top, right, bottom, left},
	}
	tm, err := tea.NewProgram(
		m,
		tea.WithOutput(os.Stderr),
		tea.WithContext(ctx),
	).Run()
	if err != nil {
		return fmt.Errorf("failed to start tea program: %w", err)
	}

	if tm == nil {
		return fmt.Errorf("failed to get selection")
	}

	m = tm.(model)
	return writeSelectedRow(os.Stdout, m.selected, o.ReturnColumn, separatorRunes[0], o.NoQuotes)
}
