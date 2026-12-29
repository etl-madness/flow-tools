package ssis

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleDTSX = `<?xml version="1.0"?>
<DTS:Executable xmlns:DTS="www.microsoft.com/SqlServer/Dts" DTS:refId="Package" DTS:ObjectName="test_pkg">
  <DTS:ConnectionManagers>
    <DTS:ConnectionManager
      DTS:refId="Package.ConnectionManagers[SRC_DB]"
      DTS:ObjectName="SRC_DB"
      DTS:DTSID="{11111111-1111-1111-1111-111111111111}"
      DTS:CreationName="OLEDB">
      <DTS:PropertyExpression DTS:Name="ConnectionString">@[User::SrcConn]</DTS:PropertyExpression>
      <DTS:ObjectData>
        <DTS:ConnectionManager DTS:ConnectionString="Data Source=srv;Initial Catalog=src;" />
      </DTS:ObjectData>
    </DTS:ConnectionManager>
  </DTS:ConnectionManagers>
  <DTS:Variables>
    <DTS:Variable DTS:Namespace="User" DTS:ObjectName="SrcConn">
      <DTS:VariableValue DTS:DataType="8">Data Source=dyn;</DTS:VariableValue>
    </DTS:Variable>
  </DTS:Variables>
  <DTS:Executables>
    <DTS:Executable DTS:refId="Package\Seq" DTS:CreationName="STOCK:SEQUENCE" DTS:ObjectName="Seq">
      <DTS:Executables>
        <DTS:Executable DTS:refId="Package\Seq\SQL1" DTS:CreationName="Microsoft.ExecuteSQLTask" DTS:ObjectName="SQL1">
          <DTS:ObjectData>
            <SQLTask:SqlTaskData SQLTask:Connection="{11111111-1111-1111-1111-111111111111}" SQLTask:SqlStatementSource="SELECT 1;" xmlns:SQLTask="www.microsoft.com/sqlserver/dts/tasks/sqltask" />
          </DTS:ObjectData>
        </DTS:Executable>
      </DTS:Executables>
    </DTS:Executable>
    <DTS:Executable DTS:refId="Package\DF" DTS:CreationName="Microsoft.Pipeline" DTS:ObjectName="DF">
      <DTS:ObjectData>
        <pipeline version="1">
          <components>
            <component name="Src" componentClassID="Microsoft.OLEDBSource">
              <properties>
                <property name="OpenRowset">[dbo].[src]</property>
                <property name="SqlCommand">SELECT * FROM [dbo].[src]</property>
              </properties>
              <connections>
                <connection connectionManagerID="{11111111-1111-1111-1111-111111111111}" />
              </connections>
            </component>
            <component name="Dst" componentClassID="Microsoft.OLEDBDestination">
              <properties>
                <property name="OpenRowset">[dbo].[dst]</property>
                <property name="FastLoadOptions">TABLOCK,CHECK_CONSTRAINTS</property>
                <property name="FastLoadKeepNulls">true</property>
              </properties>
              <connections>
                <connection connectionManagerRefId="Package.ConnectionManagers[SRC_DB]" />
              </connections>
            </component>
          </components>
        </pipeline>
      </DTS:ObjectData>
    </DTS:Executable>
  </DTS:Executables>
  <DTS:PrecedenceConstraints>
    <DTS:PrecedenceConstraint DTS:ObjectName="C1" DTS:From="Package\Seq" DTS:To="Package\DF" DTS:Value="0" DTS:Expression="@[User::Ok]" />
  </DTS:PrecedenceConstraints>
</DTS:Executable>`

func TestParseDataFlowAndNested(t *testing.T) {
	pkg, err := Parse([]byte(sampleDTSX))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if pkg.Connections[0].RefID != "Package.ConnectionManagers[SRC_DB]" {
		t.Errorf("unexpected RefID: %q", pkg.Connections[0].RefID)
	}
	if pkg.Connections[0].ConnectionStringExpr != "@[User::SrcConn]" {
		t.Errorf("unexpected ConnectionStringExpr: %q", pkg.Connections[0].ConnectionStringExpr)
	}
	if len(pkg.Variables) != 1 || pkg.Variables[0].Name != "SrcConn" {
		t.Errorf("unexpected variables: %+v", pkg.Variables)
	}
	if len(pkg.Executables[0].Executables) != 1 || pkg.Executables[0].Executables[0].SQLTask == nil {
		t.Fatalf("expected nested SQL task, got %+v", pkg.Executables[0])
	}
	df := pkg.Executables[1].DataFlow
	if df == nil || len(df.Components) != 2 {
		t.Fatalf("expected 2 DataFlow components, got %+v", df)
	}
	if df.Components[0].ConnectionRefID != "{11111111-1111-1111-1111-111111111111}" {
		t.Errorf("expected connectionManagerID fallback, got %q", df.Components[0].ConnectionRefID)
	}
	if df.Components[0].SQLCommand != "SELECT * FROM [dbo].[src]" {
		t.Errorf("unexpected SQLCommand: %q", df.Components[0].SQLCommand)
	}
	if !df.Components[1].FastLoadNulls {
		t.Errorf("expected FastLoadNulls=true")
	}
	if len(pkg.PrecedenceConstraints) != 1 || pkg.PrecedenceConstraints[0].Expression != "@[User::Ok]" {
		t.Errorf("unexpected precedence constraints: %+v", pkg.PrecedenceConstraints)
	}
}

func TestParseFileAndErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.dtsx")
	if err := os.WriteFile(path, []byte(sampleDTSX), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if _, err := ParseFile(path); err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if _, err := ParseFile(filepath.Join(dir, "missing.dtsx")); err == nil {
		t.Error("expected error for missing file")
	}
	if _, err := Parse([]byte("<broken")); err == nil {
		t.Error("expected error for invalid XML")
	}
}
