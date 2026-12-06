package sqlbuilder

import (
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var sb strings.Builder
	sb.WriteString("SELECT ")
	if len(columns) == 0 {
		sb.WriteRune('*')
	} else {
		sb.WriteString(strings.Join(columns, ", "))
	}
	sb.WriteString(" FROM ")
	sb.WriteString(table)
	sb.WriteRune(';')
	return sb.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	inserts := []string{}
	var sb strings.Builder
	if len(rows) == 0 {
		return inserts
	}

	for _, row := range rows {
		columns := []string{}
		values := []string{}

		for _, v := range row {
			columns = append(columns, v.Column)
			values = append(values, "'"+v.Value+"'")
		}

		columnString := strings.Join(columns, ", ")
		valueString := strings.Join(values, ", ")

		sb.WriteString("INSERT INTO ")
		sb.WriteString(table)
		sb.WriteString(" (")
		sb.WriteString(columnString)
		sb.WriteString(") VALUES (")
		sb.WriteString(valueString)
		sb.WriteString(");")

		inserts = append(inserts, sb.String())
		sb.Reset()
	}

	return inserts
}
