// ----------------------------------------------------------------
// schema
// Contains databse structure models
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package domain

// The whole database
type DatabaseSchema struct {
	Name    string           `json:"name"`
	Type    string           `json:"type"`
	Objects []DatabaseObject `json:"objects"`
}

// type DatabaseObjectType string

// const (
//     ObjectTypeTable DatabaseObjectType = "Table"
//     ObjectTypeView  DatabaseObjectType = "View"
// )

// Tables & Views
type DatabaseObject struct {
	Name        string       `json:"name"`
	Type        string       `json:"type"` // Table or View	- Model to DatabaseObjectType
	Columns     []Column     `json:"columns"`
	ForeignKeys []ForeignKey `json:"foreign_keys"`
}

// Table/View Column
type Column struct {
	Position     int     `json:"position"`
	Name         string  `json:"name"`
	DataType     string  `json:"data_type"`
	NotNull      bool    `json:"not_null"`
	DefaultValue *string `json:"default_value"` // a pointer because a value for a column could be NULL
	IsPrimaryKey bool    `json:"is_primary_key"`
}

// Key fields in table relations
type ForeignKey struct {
	ID              int    `json:"id"`
	Sequence        int    `json:"sequence"`
	ReferencedTable string `json:"referenced_table"`
	FromColumn      string `json:"from_column"`
	ToColumn        string `json:"to_column"`
	OnUpdate        string `json:"on_update"`
	OnDelete        string `json:"on_delete"`
}
