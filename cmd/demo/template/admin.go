package template

// DatabaseTable identifies a database table that can be browsed in the demo.
type DatabaseTable struct {
	Schema string
	Name   string
}

// QueryResult contains a bounded set of values returned by the SQL console or
// table browser. Values are formatted for display only.
type QueryResult struct {
	Columns   []string
	Rows      [][]string
	Message   string
	Error     string
	Truncated bool
}

// AdminData is the view model for the database administration page.
type AdminData struct {
	Tables            []DatabaseTable
	SQLConsoleEnabled bool
	Query             string
	Result            QueryResult
}
