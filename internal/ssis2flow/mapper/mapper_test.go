package mapper

import (
	"strings"
	"testing"

	"github.com/etl-madness/flow-tools/internal/ssis2flow/ssis"
	"github.com/etl-madness/flow-tools/pkg/flowxml"
	"github.com/etl-madness/flow-tools/pkg/report"
)

func TestTopoSortAndDataFlowToSQLBulk(t *testing.T) {
	pkg := &ssis.Package{
		Name: "xfr_cross_db_objects",
		Connections: []ssis.Connection{
			{
				Name:             "T15P.AdventureWorks2019",
				RefID:            "Package.ConnectionManagers[T15P.AdventureWorks2019]",
				ID:               "{4BB8FC8B-B144-4A45-8CAD-CF54854E393C}",
				CreationName:     "OLEDB",
				ConnectionString: "Data Source=T15P;Initial Catalog=AdventureWorks2019;",
			},
			{
				Name:             "T15P.PROTO",
				RefID:            "Package.ConnectionManagers[T15P.PROTO]",
				ID:               "{613A1D20-3142-41E6-A160-FB6A0CE967B4}",
				CreationName:     "OLEDB",
				ConnectionString: "Data Source=T15P;Initial Catalog=PROTO;",
			},
		},
		Executables: []ssis.Executable{
			{
				Name:         "Data Flow Task",
				RefID:        `Package\Data Flow Task`,
				CreationName: "Microsoft.Pipeline",
				DataFlow: &ssis.DataFlowData{
					Components: []ssis.DataFlowComponent{
						{
							Name:            "PROTO_cross_db_objects",
							ComponentClass:  "Microsoft.OLEDBSource",
							ConnectionRefID: "Package.ConnectionManagers[T15P.PROTO]",
							OpenRowset:      "[dbo].[cross_db_objects]",
						},
						{
							Name:            "Adv2019_xfr_cross_db_objects",
							ComponentClass:  "Microsoft.OLEDBDestination",
							ConnectionRefID: "Package.ConnectionManagers[T15P.AdventureWorks2019]",
							OpenRowset:      "[dbo].[xfr_cross_db_objects]",
							FastLoadOptions: "TABLOCK,CHECK_CONSTRAINTS",
							FastLoadNulls:   true,
						},
					},
				},
			},
			{
				Name:         "TRUNC AdventureWorks2019_xfr",
				RefID:        `Package\TRUNC AdventureWorks2019_xfr`,
				CreationName: "Microsoft.ExecuteSQLTask",
				SQLTask: &ssis.SQLTaskData{
					Connection: "{4BB8FC8B-B144-4A45-8CAD-CF54854E393C}",
					SQLSource:  "TRUNCATE TABLE [dbo].[xfr_cross_db_objects] ;",
				},
			},
		},
		PrecedenceConstraints: []ssis.PrecedenceConstraint{
			{
				Name: "Constraint",
				From: `Package\TRUNC AdventureWorks2019_xfr`,
				To:   `Package\Data Flow Task`,
			},
		},
	}

	rep := report.New(pkg.Name)
	p := Convert(pkg, rep)

	if len(p.Flow.Items) != 2 {
		t.Fatalf("expected 2 flow nodes, got %d", len(p.Flow.Items))
	}
	sqlNode, ok := p.Flow.Items[0].(flowxml.SQLNode)
	if !ok || sqlNode.DB != "T15P.AdventureWorks2019" {
		t.Fatalf("expected TRUNC sql node first, got %+v", p.Flow.Items[0])
	}
	bulk, ok := p.Flow.Items[1].(flowxml.SQLBulkNode)
	if !ok {
		t.Fatalf("expected SQLBulkNode second, got %T", p.Flow.Items[1])
	}
	if bulk.DB != "T15P.PROTO" || bulk.TargetDB != "T15P.AdventureWorks2019" || !bulk.Tablock || !bulk.CheckConstraints || !bulk.KeepNulls {
		t.Errorf("unexpected bulk node: %+v", bulk)
	}
	if bulk.Query != "SELECT * FROM [dbo].[cross_db_objects]" {
		t.Errorf("unexpected bulk query: %q", bulk.Query)
	}
}

func TestConvertAllBranchesAndStubs(t *testing.T) {
	pkg := &ssis.Package{
		Name: "full.pkg",
		Connections: []ssis.Connection{
			{
				Name:                 "DynPG",
				ID:                   "{PG-1}",
				CreationName:         "ADO.NET:Npgsql",
				ConnectionString:     "Host=pg;Database=app;",
				ConnectionStringExpr: "@[User::PgConn]",
			},
			{
				Name:             "StaticMySQL",
				ID:               "{MY-1}",
				CreationName:     "MySQL",
				ConnectionString: "",
			},
		},
		Variables: []ssis.Variable{
			{Namespace: "User", Name: "IntVar", DataType: "3", Value: "42"},
			{Namespace: "User", Name: "BoolVar", DataType: "11", Value: "true"},
			{Namespace: "User", Name: "FloatVar", DataType: "5", Value: "3.14"},
			{Namespace: "User", Name: "DateVar", DataType: "7", Value: "2026-01-01"},
			{Namespace: "User", Name: "StrVar", DataType: "8", Value: "hello"},
		},
		Executables: []ssis.Executable{
			{
				Name:         "Seq",
				CreationName: "STOCK:SEQUENCE",
				Executables: []ssis.Executable{
					{
						Name:         "ComplexDF",
						CreationName: "Microsoft.Pipeline",
						DataFlow: &ssis.DataFlowData{
							Components: []ssis.DataFlowComponent{
								{Name: "S", ComponentClass: "Microsoft.OLEDBSource"},
								{Name: "T", ComponentClass: "Microsoft.DerivedColumn"},
								{Name: "D", ComponentClass: "Microsoft.OLEDBDestination"},
							},
						},
					},
					{
						Name:         "SqlCmdDF",
						CreationName: "Microsoft.Pipeline",
						DataFlow: &ssis.DataFlowData{
							Components: []ssis.DataFlowComponent{
								{Name: "S", ComponentClass: "Microsoft.OLEDBSource", SQLCommand: "SELECT id FROM t"},
								{Name: "D", ComponentClass: "Microsoft.OLEDBDestination", OpenRowset: "[dbo].[dst]"},
							},
						},
					},
					{
						Name:         "EmptyQueryDF",
						CreationName: "Microsoft.Pipeline",
						DataFlow: &ssis.DataFlowData{
							Components: []ssis.DataFlowComponent{
								{Name: "S", ComponentClass: "Microsoft.OLEDBSource"},
								{Name: "D", ComponentClass: "Microsoft.OLEDBDestination", OpenRowset: "[dbo].[dst]"},
							},
						},
					},
					{
						Name:         "MissingDstDF",
						CreationName: "Microsoft.Pipeline",
						DataFlow: &ssis.DataFlowData{
							Components: []ssis.DataFlowComponent{
								{Name: "S", ComponentClass: "Microsoft.OLEDBSource", OpenRowset: "[dbo].[src]"},
								{Name: "X", ComponentClass: "Microsoft.Other"},
							},
						},
					},
				},
			},
			{
				Name:         "UnresolvedSQL",
				CreationName: "Microsoft.ExecuteSQLTask",
				SQLTask:      &ssis.SQLTaskData{Connection: "{MISSING}", SQLSource: "SELECT 1;"},
			},
			{Name: "MyScript", CreationName: "Microsoft.ScriptTask"},
			{Name: "UnknownTask", CreationName: "Custom.Weird"},
		},
	}

	rep := report.New(pkg.Name)
	p := ConvertWithOptions(pkg, rep, Options{IncludeConnStrings: false})

	if len(p.Databases.Items) != 2 {
		t.Fatalf("expected 2 databases, got %d", len(p.Databases.Items))
	}
	if p.Databases.Items[0].Driver != "postgres" || p.Databases.Items[1].Driver != "mysql" {
		t.Errorf("unexpected drivers: %+v", p.Databases.Items)
	}

	grp, ok := p.Flow.Items[0].(flowxml.GroupNode)
	if !ok || len(grp.Children) != 4 {
		t.Fatalf("expected group with 4 children, got %+v", p.Flow.Items[0])
	}
	if _, ok := grp.Children[0].(flowxml.ScriptNode); !ok {
		t.Errorf("expected complex DF to be stubbed as ScriptNode")
	}
	if bulk, ok := grp.Children[1].(flowxml.SQLBulkNode); !ok || bulk.Query != "SELECT id FROM t" {
		t.Errorf("expected SqlCmdDF to map to SQLBulkNode, got %+v", grp.Children[1])
	}
	if _, ok := grp.Children[2].(flowxml.ScriptNode); !ok {
		t.Errorf("expected EmptyQueryDF to be stubbed as ScriptNode")
	}
	if _, ok := grp.Children[3].(flowxml.ScriptNode); !ok {
		t.Errorf("expected MissingDstDF to be stubbed as ScriptNode")
	}
	if _, ok := p.Flow.Items[2].(flowxml.ScriptNode); !ok {
		t.Errorf("expected ScriptTask to map to ScriptNode")
	}
	if _, ok := p.Flow.Items[3].(flowxml.ScriptNode); !ok {
		t.Errorf("expected UnknownTask to map to ScriptNode")
	}
}

func TestTopoSortCycle(t *testing.T) {
	execs := []ssis.Executable{
		{Name: "A", RefID: "A"},
		{Name: "B", RefID: "B"},
	}
	pcs := []ssis.PrecedenceConstraint{
		{From: "A", To: "B"},
		{From: "B", To: "A"},
	}
	got := topoSortExecutables(execs, pcs)
	if len(got) != 2 || got[0].Name != "A" || got[1].Name != "B" {
		t.Errorf("expected cycle fallback to preserve order, got %+v", got)
	}
}

func TestHelpers(t *testing.T) {
	if inferDriver("Oracle", "") != "oracle" {
		t.Error("expected oracle")
	}
	if inferDriver("SQLite", "") != "sqlite" {
		t.Error("expected sqlite")
	}
	if inferDriver("MySQL", "") != "mysql" {
		t.Error("expected mysql")
	}
	if sanitizeID("   ") != "unnamed" {
		t.Error("expected unnamed")
	}
	if sanitizeID("a.b:c d") != "a_b_c_d" {
		t.Errorf("unexpected sanitizeID: %q", sanitizeID("a.b:c d"))
	}
	if got := translateSSISVars("@[User::A]+@[System::B]"); !strings.Contains(got, "{{User_A}}") || !strings.Contains(got, "{{System_B}}") {
		t.Errorf("unexpected translateSSISVars: %q", got)
	}
}
