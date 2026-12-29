package ssis

// Package is a normalized representation of an SSIS .dtsx package.
type Package struct {
	Name                  string
	Connections           []Connection
	Variables             []Variable
	Executables           []Executable
	PrecedenceConstraints []PrecedenceConstraint
}

// Connection represents an SSIS ConnectionManager.
type Connection struct {
	Name                 string
	RefID                string
	ID                   string
	CreationName         string
	ConnectionString     string
	ConnectionStringExpr string // From <DTS:PropertyExpression DTS:Name="ConnectionString">
}

// Variable represents an SSIS Package/Container variable.
type Variable struct {
	Namespace string
	Name      string
	DataType  string
	Value     string
}

// Executable represents a Control Flow task or container.
type Executable struct {
	Name         string
	RefID        string
	CreationName string
	Description  string
	SQLTask      *SQLTaskData
	DataFlow     *DataFlowData
	Executables  []Executable
}

// SQLTaskData captures Execute SQL Task properties.
type SQLTaskData struct {
	Connection string
	SQLSource  string
}

// DataFlowData captures the inner <pipeline> of a Microsoft.Pipeline Data Flow Task.
type DataFlowData struct {
	Components []DataFlowComponent
}

// DataFlowComponent represents a source or destination component inside a Data Flow Task.
type DataFlowComponent struct {
	Name            string
	ComponentClass  string
	ConnectionRefID string
	OpenRowset      string
	SQLCommand      string
	FastLoadOptions string
	FastLoadNulls   bool
}

// PrecedenceConstraint links two Control Flow executables.
type PrecedenceConstraint struct {
	Name       string
	From       string
	To         string
	Value      string // Success (0), Failure (1), Completion (2)
	Expression string
}
