package mapper

import (
	"regexp"
	"strings"

	"github.com/etl-madness/flow-tools/internal/ssis2flow/ssis"
	"github.com/etl-madness/flow-tools/pkg/flowxml"
	"github.com/etl-madness/flow-tools/pkg/report"
)

var (
	ssisVarExprRe = regexp.MustCompile(`@\[([A-Za-z0-9_]+)::([A-Za-z0-9_]+)\]`)
	templateVarRe = regexp.MustCompile(`\{\{([A-Za-z0-9_-]+)\}\}`)
)

// Options controls optional behavior during SSIS-to-flowcore conversion.
type Options struct {
	// IncludeConnStrings populates generated connection-string <variable> values
	// with the static ConnectionString extracted from the .dtsx file.
	IncludeConnStrings bool
}

// Convert maps a parsed SSIS Package into an XSD-compliant flowxml.Pipeline using default options
// (IncludeConnStrings: true).
func Convert(pkg *ssis.Package, rep *report.Report) *flowxml.Pipeline {
	return ConvertWithOptions(pkg, rep, Options{IncludeConnStrings: true})
}

// ConvertWithOptions maps a parsed SSIS Package into an XSD-compliant flowxml.Pipeline.
func ConvertWithOptions(pkg *ssis.Package, rep *report.Report, opts Options) *flowxml.Pipeline {
	p := &flowxml.Pipeline{
		XmlnsXSI:                  flowxml.DefaultXMLNSXSI,
		NoNamespaceSchemaLocation: flowxml.DefaultNoNamespaceSchemaLoc,
		Name:                      pkg.Name,
		ID:                        sanitizeID(pkg.Name),
	}

	vars := &flowxml.Variables{}
	definedVars := make(map[string]bool)

	for _, v := range pkg.Variables {
		name := sanitizeID(v.Namespace + "_" + v.Name)
		vars.Items = append(vars.Items, flowxml.Variable{
			Name:  name,
			Type:  mapVarType(v.DataType),
			Value: v.Value,
		})
		definedVars[strings.ToLower(name)] = true
	}

	// Build lookup maps (DTSID GUID and RefID) -> defined database Name (case-insensitive).
	connLookup := make(map[string]string, len(pkg.Connections)*2)

	if len(pkg.Connections) > 0 {
		dbs := &flowxml.Databases{}
		for _, c := range pkg.Connections {
			if c.ID != "" {
				connLookup[strings.ToLower(strings.TrimSpace(c.ID))] = c.Name
			}
			if c.RefID != "" {
				connLookup[strings.ToLower(strings.TrimSpace(c.RefID))] = c.Name
			}

			driver := inferDriver(c.CreationName, c.ConnectionString+" "+c.ConnectionStringExpr)
			connStr := ""
			if c.ConnectionStringExpr != "" {
				connStr = translateSSISVars(c.ConnectionStringExpr)
				for _, m := range templateVarRe.FindAllStringSubmatch(connStr, -1) {
					vName := m[1]
					if !definedVars[strings.ToLower(vName)] {
						val := ""
						if opts.IncludeConnStrings {
							val = c.ConnectionString
						}
						vars.Items = append(vars.Items, flowxml.Variable{
							Name:        vName,
							Type:        "string",
							Value:       val,
							Description: "Referenced by connection " + c.Name + " PropertyExpression",
						})
						definedVars[strings.ToLower(vName)] = true
						rep.Add(report.SeverityManualReview, vName,
							"Added missing variable definition referenced by connection "+c.Name+"; verify its value before running.")
					}
				}
				rep.Add(report.SeverityInfo, c.Name,
					"Mapped dynamic ConnectionString PropertyExpression "+c.ConnectionStringExpr+" -> "+connStr+".")
			} else {
				varName := "DB_" + strings.ToUpper(sanitizeID(c.Name)) + "_CONN"
				connStr = "{{" + varName + "}}"
				if !definedVars[strings.ToLower(varName)] {
					val := ""
					if opts.IncludeConnStrings {
						val = c.ConnectionString
					}
					vars.Items = append(vars.Items, flowxml.Variable{
						Name:        varName,
						Type:        "string",
						Value:       val,
						Description: "Connection string for " + c.Name + " (" + c.CreationName + ")",
					})
					definedVars[strings.ToLower(varName)] = true
				}
				if opts.IncludeConnStrings && c.ConnectionString != "" {
					rep.Add(report.SeverityManualReview, c.Name,
						"Extracted static connection string into variable "+varName+"; verify no secrets are committed ("+c.CreationName+").")
				} else {
					rep.Add(report.SeverityManualReview, c.Name,
						"Replaced static connection string with "+connStr+" and added variable definition "+varName+"; set its value before running ("+c.CreationName+").")
				}
			}

			dbs.Items = append(dbs.Items, flowxml.Database{
				Name:             c.Name,
				ID:               sanitizeID(c.Name),
				Driver:           driver,
				ConnectionString: connStr,
				Description:      "Converted from SSIS " + c.CreationName,
			})
		}
		p.Databases = dbs
	}

	if len(vars.Items) > 0 {
		p.Variables = vars
	}

	// Topologically order top-level executables using PrecedenceConstraints.
	ordered := topoSortExecutables(pkg.Executables, pkg.PrecedenceConstraints)
	flow := &flowxml.Nodes{}
	for _, e := range ordered {
		flow.Items = append(flow.Items, mapExecutable(e, connLookup, rep))
	}
	if len(flow.Items) > 0 {
		p.Flow = flow
	}

	if len(pkg.PrecedenceConstraints) > 0 {
		rep.Add(report.SeverityApproximated, "PrecedenceConstraints",
			"Control flow ordering sorted topologically from PrecedenceConstraints; verify Failure/Completion branches and expressions.")
	}

	return p
}

// topoSortExecutables orders executables using Kahn's algorithm on PrecedenceConstraints.
// Preserves original XML order when there are no constraints or for ties/cycles.
func topoSortExecutables(execs []ssis.Executable, pcs []ssis.PrecedenceConstraint) []ssis.Executable {
	if len(pcs) == 0 || len(execs) <= 1 {
		return execs
	}

	indexByRef := make(map[string]int, len(execs))
	for i, e := range execs {
		if e.RefID != "" {
			indexByRef[strings.ToLower(strings.TrimSpace(e.RefID))] = i
		}
	}

	adj := make([][]int, len(execs))
	inDegree := make([]int, len(execs))
	for _, pc := range pcs {
		fromIdx, okFrom := indexByRef[strings.ToLower(strings.TrimSpace(pc.From))]
		toIdx, okTo := indexByRef[strings.ToLower(strings.TrimSpace(pc.To))]
		if okFrom && okTo && fromIdx != toIdx {
			adj[fromIdx] = append(adj[fromIdx], toIdx)
			inDegree[toIdx]++
		}
	}

	var queue []int
	for i := range execs {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	result := make([]ssis.Executable, 0, len(execs))
	visited := make([]bool, len(execs))
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if visited[curr] {
			continue
		}
		visited[curr] = true
		result = append(result, execs[curr])
		for _, next := range adj[curr] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	// Append any remaining nodes (e.g., in case of a cycle) in original order.
	for i, e := range execs {
		if !visited[i] {
			result = append(result, e)
		}
	}
	return result
}

func mapExecutable(e ssis.Executable, connLookup map[string]string, rep *report.Report) flowxml.Node {
	cn := strings.ToLower(e.CreationName)
	id := sanitizeID(e.Name)

	switch {
	case strings.Contains(cn, "executesqltask") || e.SQLTask != nil:
		node := flowxml.SQLNode{
			ID:          id,
			Description: e.Description,
		}
		if e.SQLTask != nil {
			node.DB = resolveConn(e.SQLTask.Connection, connLookup, e.Name, rep)
			node.Query = strings.TrimSpace(e.SQLTask.SQLSource)
		}
		rep.Add(report.SeverityInfo, e.Name, "Mapped Execute SQL Task to <sql> node.")
		return node

	case strings.Contains(cn, "sequence"):
		grp := flowxml.GroupNode{
			ID:          id,
			Name:        e.Name,
			Description: e.Description,
		}
		for _, child := range e.Executables {
			grp.Children = append(grp.Children, mapExecutable(child, connLookup, rep))
		}
		rep.Add(report.SeverityInfo, e.Name, "Mapped Sequence Container to <group> node.")
		return grp

	case strings.Contains(cn, "pipeline"):
		if bulk, ok := tryMapDataFlowToBulk(e, id, connLookup, rep); ok {
			rep.Add(report.SeverityInfo, e.Name,
				"Mapped simple OLE DB Source -> OLE DB Destination Data Flow Task to <sql_bulk> node.")
			return bulk
		}
		rep.Add(report.SeverityManualReview, e.Name,
			"Data Flow Task stubbed as <script>; push transforms to <sql>/<sql_bulk>.")
		return flowxml.ScriptNode{
			ID:          id,
			Language:    "shell",
			Description: "TODO: Migrate SSIS Data Flow Task: " + e.Name,
			Body:        "echo 'TODO: implement Data Flow Task " + e.Name + "' >&2 && exit 1",
		}

	case strings.Contains(cn, "scripttask"):
		rep.Add(report.SeverityUnsupported, e.Name,
			"Script Task (C#/VB.NET) stubbed as <script>; requires manual migration.")
		return flowxml.ScriptNode{
			ID:          id,
			Language:    "dotnet-script",
			Description: "TODO: Migrate SSIS Script Task: " + e.Name,
			Body:        "// TODO: migrate SSIS Script Task: " + e.Name,
		}

	default:
		rep.Add(report.SeverityUnsupported, e.Name,
			"Unmapped SSIS CreationName: "+e.CreationName)
		return flowxml.ScriptNode{
			ID:          id,
			Language:    "shell",
			Description: "TODO: Unmapped SSIS task (" + e.CreationName + ")",
			Body:        "echo 'TODO: unmapped SSIS task " + e.Name + "' >&2 && exit 1",
		}
	}
}

func tryMapDataFlowToBulk(e ssis.Executable, id string, connLookup map[string]string, rep *report.Report) (flowxml.SQLBulkNode, bool) {
	if e.DataFlow == nil || len(e.DataFlow.Components) != 2 {
		return flowxml.SQLBulkNode{}, false
	}

	var src, dst *ssis.DataFlowComponent
	for i := range e.DataFlow.Components {
		c := &e.DataFlow.Components[i]
		class := strings.ToLower(c.ComponentClass)
		if strings.Contains(class, "oledbsource") {
			src = c
		} else if strings.Contains(class, "oledbdestination") {
			dst = c
		}
	}
	if src == nil || dst == nil || dst.OpenRowset == "" {
		return flowxml.SQLBulkNode{}, false
	}

	query := src.SQLCommand
	if query == "" && src.OpenRowset != "" {
		query = "SELECT * FROM " + src.OpenRowset
	}
	if query == "" {
		return flowxml.SQLBulkNode{}, false
	}

	opts := strings.ToUpper(dst.FastLoadOptions)
	return flowxml.SQLBulkNode{
		ID:               id,
		DB:               resolveConn(src.ConnectionRefID, connLookup, e.Name, rep),
		TargetDB:         resolveConn(dst.ConnectionRefID, connLookup, e.Name, rep),
		TargetTable:      dst.OpenRowset,
		Tablock:          strings.Contains(opts, "TABLOCK"),
		CheckConstraints: strings.Contains(opts, "CHECK_CONSTRAINTS"),
		KeepNulls:        dst.FastLoadNulls,
		Description:      e.Description,
		Query:            query,
	}, true
}

func resolveConn(raw string, connLookup map[string]string, taskName string, rep *report.Report) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if name, ok := connLookup[strings.ToLower(trimmed)]; ok {
		return name
	}
	rep.Add(report.SeverityManualReview, taskName,
		"Could not resolve SQL connection reference "+trimmed+" to a defined <database> name.")
	return trimmed
}

func translateSSISVars(expr string) string {
	return ssisVarExprRe.ReplaceAllStringFunc(expr, func(match string) string {
		parts := ssisVarExprRe.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		return "{{" + sanitizeID(parts[1]+"_"+parts[2]) + "}}"
	})
}

func mapVarType(dt string) string {
	switch strings.TrimSpace(dt) {
	case "3", "20", "16", "2", "17", "18", "19", "21":
		return "int"
	case "11":
		return "bool"
	case "4", "5", "6", "14":
		return "float"
	case "7", "133", "134", "135":
		return "datetime"
	default:
		return "string"
	}
}

func inferDriver(creationName, connStr string) string {
	s := strings.ToLower(creationName + " " + connStr)
	switch {
	case strings.Contains(s, "postgres") || strings.Contains(s, "npgsql"):
		return "postgres"
	case strings.Contains(s, "mysql"):
		return "mysql"
	case strings.Contains(s, "oracle"):
		return "oracle"
	case strings.Contains(s, "sqlite"):
		return "sqlite"
	default:
		return "sqlserver"
	}
}

func sanitizeID(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' || r == ':' {
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "unnamed"
	}
	return b.String()
}
