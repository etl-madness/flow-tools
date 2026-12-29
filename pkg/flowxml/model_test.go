package flowxml

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestMarshalPipeline(t *testing.T) {
	p := &Pipeline{
		XmlnsXSI:                  DefaultXMLNSXSI,
		NoNamespaceSchemaLocation: DefaultNoNamespaceSchemaLoc,
		Name:                      "Sample",
		ID:                        "Sample",
		Variables:                 &Variables{Items: []Variable{{Name: "ENV", Type: "string", Value: "prod"}}},
		Databases:                 &Databases{Items: []Database{{ID: "DW", Name: "DW", Driver: "sqlserver", ConnectionString: "{{DB_DW_CONN}}"}}},
		Flow: &Nodes{
			Items: []Node{
				SQLNode{ID: "Trunc", DB: "DW", Description: "Clear staging", Query: "TRUNCATE TABLE stg;"},
				SQLBulkNode{
					ID:               "Copy",
					DB:               "SRC",
					TargetDB:         "DW",
					TargetTable:      "[dbo].[dst]",
					Tablock:          true,
					CheckConstraints: true,
					Query:            "SELECT * FROM [dbo].[src]",
				},
				GroupNode{
					ID:          "Seq1",
					Name:        "Sequence 1",
					Transaction: true,
					DB:          "DW",
					Children: []Node{
						ScriptNode{ID: "Stub", Language: "shell", Body: "echo hi"},
					},
				},
			},
		},
	}

	out, err := Marshal(p)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	s := string(out)
	if !strings.HasPrefix(s, xml.Header) {
		t.Errorf("expected XML header")
	}
	for _, want := range []string{
		`<sql_bulk id="Copy" db="SRC" target_db="DW" target_table="[dbo].[dst]" tablock="true" check_constraints="true">SELECT * FROM [dbo].[src]</sql_bulk>`,
		`<sql id="Trunc" db="DW" description="Clear staging">TRUNCATE TABLE stg;</sql>`,
		`<group id="Seq1" name="Sequence 1" transaction="true" db="DW">`,
		`<script id="Stub" language="shell">echo hi</script>`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s\n%s", want, s)
		}
	}
}
