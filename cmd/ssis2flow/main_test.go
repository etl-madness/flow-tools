package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cliSampleDTSX = `<?xml version="1.0"?>
<DTS:Executable xmlns:DTS="www.microsoft.com/SqlServer/Dts" DTS:ObjectName="cli_pkg">
  <DTS:ConnectionManagers>
    <DTS:ConnectionManager DTS:ObjectName="DB1" DTS:DTSID="{1}" DTS:CreationName="OLEDB">
      <DTS:PropertyExpression DTS:Name="ConnectionString">@[User::C1]</DTS:PropertyExpression>
      <DTS:ObjectData>
        <DTS:ConnectionManager DTS:ConnectionString="Data Source=srv;Initial Catalog=db;" />
      </DTS:ObjectData>
    </DTS:ConnectionManager>
  </DTS:ConnectionManagers>
  <DTS:Variables>
    <DTS:Variable DTS:Namespace="User" DTS:ObjectName="C1">
      <DTS:VariableValue DTS:DataType="8">Data Source=srv;Initial Catalog=db;</DTS:VariableValue>
    </DTS:Variable>
  </DTS:Variables>
  <DTS:Executables>
    <DTS:Executable DTS:CreationName="Microsoft.ExecuteSQLTask" DTS:ObjectName="Step1">
      <DTS:ObjectData>
        <SQLTask:SqlTaskData SQLTask:Connection="{1}" SQLTask:SqlStatementSource="SELECT 1;" xmlns:SQLTask="www.microsoft.com/sqlserver/dts/tasks/sqltask" />
      </DTS:ObjectData>
    </DTS:Executable>
  </DTS:Executables>
</DTS:Executable>`

func TestRunAnalyzeAndConvert(t *testing.T) {
	usage()

	dir := t.TempDir()
	dtsxPath := filepath.Join(dir, "cli_pkg.dtsx")
	if err := os.WriteFile(dtsxPath, []byte(cliSampleDTSX), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	runAnalyze([]string{dtsxPath})

	outDir := filepath.Join(dir, "out")
	runConvert([]string{"--out", outDir, dtsxPath})

	xmlBytes, err := os.ReadFile(filepath.Join(outDir, "cli_pkg.xml"))
	if err != nil {
		t.Fatalf("ReadFile xml failed: %v", err)
	}
	if !strings.Contains(string(xmlBytes), `value="Data Source=srv;Initial Catalog=db;"`) {
		t.Errorf("expected default xml to contain connection string, got:\n%s", string(xmlBytes))
	}
	if _, err := os.Stat(filepath.Join(outDir, "cli_pkg.report.md")); err != nil {
		t.Errorf("missing markdown report: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "cli_pkg.report.json")); err != nil {
		t.Errorf("missing json report: %v", err)
	}
}
