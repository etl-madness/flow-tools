package ssis

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"
)

type rawPropertyExpression struct {
	Name  string `xml:"Name,attr"`
	Value string `xml:",chardata"`
}

type rawDataFlowComponent struct {
	Name           string `xml:"name,attr"`
	ComponentClass string `xml:"componentClassID,attr"`
	Properties     struct {
		Items []struct {
			Name  string `xml:"name,attr"`
			Value string `xml:",chardata"`
		} `xml:"property"`
	} `xml:"properties"`
	Connections struct {
		Items []struct {
			ConnectionManagerID    string `xml:"connectionManagerID,attr"`
			ConnectionManagerRefID string `xml:"connectionManagerRefId,attr"`
		} `xml:"connection"`
	} `xml:"connections"`
}

type rawExecutable struct {
	ObjectName   string `xml:"ObjectName,attr"`
	RefID        string `xml:"refId,attr"`
	CreationName string `xml:"CreationName,attr"`
	Description  string `xml:"Description,attr"`

	ConnectionManagers struct {
		Items []struct {
			ObjectName          string                  `xml:"ObjectName,attr"`
			RefID               string                  `xml:"refId,attr"`
			DTSID               string                  `xml:"DTSID,attr"`
			CreationName        string                  `xml:"CreationName,attr"`
			PropertyExpressions []rawPropertyExpression `xml:"PropertyExpression"`
			ObjectData          struct {
				ConnMgr struct {
					ConnectionString string `xml:"ConnectionString,attr"`
				} `xml:"ConnectionManager"`
			} `xml:"ObjectData"`
		} `xml:"ConnectionManager"`
	} `xml:"ConnectionManagers"`

	Variables struct {
		Items []struct {
			Namespace string `xml:"Namespace,attr"`
			Name      string `xml:"ObjectName,attr"`
			Value     struct {
				DataType string `xml:"DataType,attr"`
				Text     string `xml:",chardata"`
			} `xml:"VariableValue"`
		} `xml:"Variable"`
	} `xml:"Variables"`

	Executables struct {
		Items []rawExecutable `xml:"Executable"`
	} `xml:"Executables"`

	PrecedenceConstraints struct {
		Items []struct {
			ObjectName string `xml:"ObjectName,attr"`
			From       string `xml:"From,attr"`
			To         string `xml:"To,attr"`
			Value      string `xml:"Value,attr"`
			Expression string `xml:"Expression,attr"`
		} `xml:"PrecedenceConstraint"`
	} `xml:"PrecedenceConstraints"`

	ObjectData struct {
		SQLTask struct {
			Connection   string `xml:"Connection,attr"`
			SQLStatement string `xml:"SqlStatementSource,attr"`
		} `xml:"SqlTaskData"`
		Pipeline struct {
			Components struct {
				Items []rawDataFlowComponent `xml:"component"`
			} `xml:"components"`
		} `xml:"pipeline"`
	} `xml:"ObjectData"`
}

// ParseFile reads and parses a .dtsx XML file into a normalized Package.
func ParseFile(path string) (*Package, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return Parse(data)
}

// Parse parses raw .dtsx XML bytes into a normalized Package.
func Parse(data []byte) (*Package, error) {
	var root rawExecutable
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("unmarshal dtsx xml: %w", err)
	}

	pkg := &Package{
		Name: root.ObjectName,
	}

	for _, c := range root.ConnectionManagers.Items {
		connExpr := ""
		for _, pe := range c.PropertyExpressions {
			if strings.EqualFold(strings.TrimSpace(pe.Name), "ConnectionString") {
				connExpr = strings.TrimSpace(pe.Value)
				break
			}
		}
		pkg.Connections = append(pkg.Connections, Connection{
			Name:                 c.ObjectName,
			RefID:                c.RefID,
			ID:                   c.DTSID,
			CreationName:         c.CreationName,
			ConnectionString:     c.ObjectData.ConnMgr.ConnectionString,
			ConnectionStringExpr: connExpr,
		})
	}

	for _, v := range root.Variables.Items {
		pkg.Variables = append(pkg.Variables, Variable{
			Namespace: v.Namespace,
			Name:      v.Name,
			DataType:  v.Value.DataType,
			Value:     v.Value.Text,
		})
	}

	for _, e := range root.Executables.Items {
		pkg.Executables = append(pkg.Executables, convertExec(e))
	}

	for _, pc := range root.PrecedenceConstraints.Items {
		pkg.PrecedenceConstraints = append(pkg.PrecedenceConstraints, PrecedenceConstraint{
			Name:       pc.ObjectName,
			From:       pc.From,
			To:         pc.To,
			Value:      pc.Value,
			Expression: pc.Expression,
		})
	}

	return pkg, nil
}

func convertExec(r rawExecutable) Executable {
	exec := Executable{
		Name:         r.ObjectName,
		RefID:        r.RefID,
		CreationName: r.CreationName,
		Description:  r.Description,
	}
	if r.ObjectData.SQLTask.SQLStatement != "" || r.ObjectData.SQLTask.Connection != "" {
		exec.SQLTask = &SQLTaskData{
			Connection: r.ObjectData.SQLTask.Connection,
			SQLSource:  r.ObjectData.SQLTask.SQLStatement,
		}
	}
	if len(r.ObjectData.Pipeline.Components.Items) > 0 {
		df := &DataFlowData{}
		for _, rc := range r.ObjectData.Pipeline.Components.Items {
			comp := DataFlowComponent{
				Name:           rc.Name,
				ComponentClass: rc.ComponentClass,
			}
			for _, prop := range rc.Properties.Items {
				val := strings.TrimSpace(prop.Value)
				switch prop.Name {
				case "OpenRowset":
					comp.OpenRowset = val
				case "SqlCommand":
					comp.SQLCommand = val
				case "FastLoadOptions":
					comp.FastLoadOptions = val
				case "FastLoadKeepNulls":
					comp.FastLoadNulls = strings.EqualFold(val, "true")
				}
			}
			if len(rc.Connections.Items) > 0 {
				if rc.Connections.Items[0].ConnectionManagerRefID != "" {
					comp.ConnectionRefID = rc.Connections.Items[0].ConnectionManagerRefID
				} else {
					comp.ConnectionRefID = rc.Connections.Items[0].ConnectionManagerID
				}
			}
			df.Components = append(df.Components, comp)
		}
		exec.DataFlow = df
	}
	for _, child := range r.Executables.Items {
		exec.Executables = append(exec.Executables, convertExec(child))
	}
	return exec
}
