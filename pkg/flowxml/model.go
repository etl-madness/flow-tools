package flowxml

import (
	"encoding/xml"
	"strings"
)

const (
	DefaultXMLNSXSI             = "http://www.w3.org/2001/XMLSchema-instance"
	DefaultNoNamespaceSchemaLoc = "http://raw.githubusercontent.com/etl-madness/flowcore/main/xsd/pipeline.xsd"
)

// Pipeline matches the root <pipeline> element in xsd/pipeline.xsd.
type Pipeline struct {
	XMLName                   xml.Name   `xml:"pipeline"`
	XmlnsXSI                  string     `xml:"xmlns:xsi,attr,omitempty"`
	NoNamespaceSchemaLocation string     `xml:"xsi:noNamespaceSchemaLocation,attr,omitempty"`
	Name                      string     `xml:"name,attr,omitempty"`
	ID                        string     `xml:"id,attr,omitempty"`
	Description               string     `xml:"description,attr,omitempty"`
	Variables                 *Variables `xml:"variables,omitempty"`
	Databases                 *Databases `xml:"databases,omitempty"`
	Preflight                 *Nodes     `xml:"preflight,omitempty"`
	Flow                      *Nodes     `xml:"flow,omitempty"`
}

// Variables matches VariablesType.
type Variables struct {
	Description string     `xml:"description,attr,omitempty"`
	Items       []Variable `xml:"variable"`
}

// Variable matches VariableType.
type Variable struct {
	ID          string `xml:"id,attr,omitempty"`
	Name        string `xml:"name,attr"`
	Type        string `xml:"type,attr,omitempty"`
	Value       string `xml:"value,attr"`
	Description string `xml:"description,attr,omitempty"`
}

// Databases matches DatabasesType.
type Databases struct {
	Description string     `xml:"description,attr,omitempty"`
	Items       []Database `xml:"database"`
}

// Database matches DatabaseType.
type Database struct {
	ID               string `xml:"id,attr,omitempty"`
	Name             string `xml:"name,attr"`
	Driver           string `xml:"driver,attr,omitempty"`
	ConnectionString string `xml:"connection_string,attr,omitempty"`
	Description      string `xml:"description,attr,omitempty"`
}

// Nodes matches PipelineNodesType and serializes concrete XSD elements in order.
type Nodes struct {
	Items []Node
}

// Node is implemented by concrete flowcore node types.
type Node interface {
	isFlowNode()
}

// MarshalXML emits each concrete node as its exact XSD element tag.
func (n Nodes) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, item := range n.Items {
		if err := e.Encode(item); err != nil {
			return err
		}
	}
	return e.EncodeToken(start.End())
}

// SQLNode matches SqlType (<sql id="..." db="...">SELECT ...</sql>).
type SQLNode struct {
	XMLName     xml.Name `xml:"sql"`
	ID          string   `xml:"id,attr,omitempty"`
	DB          string   `xml:"db,attr,omitempty"`
	Description string   `xml:"description,attr,omitempty"`
	Query       string   `xml:",chardata"`
}

func (SQLNode) isFlowNode() {}

// SQLBulkNode matches SqlBulkType (<sql_bulk id="..." db="..." target_db="..." target_table="...">SELECT ...</sql_bulk>).
type SQLBulkNode struct {
	XMLName          xml.Name `xml:"sql_bulk"`
	ID               string   `xml:"id,attr,omitempty"`
	DB               string   `xml:"db,attr,omitempty"`
	TargetDB         string   `xml:"target_db,attr,omitempty"`
	TargetTable      string   `xml:"target_table,attr"`
	Tablock          bool     `xml:"tablock,attr,omitempty"`
	CheckConstraints bool     `xml:"check_constraints,attr,omitempty"`
	KeepNulls        bool     `xml:"keep_nulls,attr,omitempty"`
	Description      string   `xml:"description,attr,omitempty"`
	Query            string   `xml:",chardata"`
}

func (SQLBulkNode) isFlowNode() {}

// GroupNode matches GroupType (<group id="..." name="...">...</group>).
type GroupNode struct {
	XMLName     xml.Name `xml:"group"`
	ID          string   `xml:"id,attr,omitempty"`
	Name        string   `xml:"name,attr,omitempty"`
	Transaction bool     `xml:"transaction,attr,omitempty"`
	DB          string   `xml:"db,attr,omitempty"`
	Description string   `xml:"description,attr,omitempty"`
	Children    []Node   `xml:"-"`
}

func (GroupNode) isFlowNode() {}

// MarshalXML writes GroupNode attributes followed by its child flow nodes.
func (g GroupNode) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Name.Local = "group"
	if g.ID != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "id"}, Value: g.ID})
	}
	if g.Name != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "name"}, Value: g.Name})
	}
	if g.Transaction {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "transaction"}, Value: "true"})
	}
	if g.DB != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "db"}, Value: g.DB})
	}
	if g.Description != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "description"}, Value: g.Description})
	}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	for _, child := range g.Children {
		if err := e.Encode(child); err != nil {
			return err
		}
	}
	return e.EncodeToken(start.End())
}

// ScriptNode matches ScriptType (<script id="..." language="shell">...</script>).
type ScriptNode struct {
	XMLName     xml.Name `xml:"script"`
	ID          string   `xml:"id,attr,omitempty"`
	Language    string   `xml:"language,attr,omitempty"`
	Description string   `xml:"description,attr,omitempty"`
	Body        string   `xml:",chardata"`
}

func (ScriptNode) isFlowNode() {}

// Marshal serializes a Pipeline to indented XML with the standard XML header.
func Marshal(p *Pipeline) ([]byte, error) {
	body, err := xml.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	out := strings.TrimSpace(string(body)) + "\n"
	return append([]byte(xml.Header), []byte(out)...), nil
}
