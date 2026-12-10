package forge

import (
 "context"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestAuditRejectStaleSurefireReports(t *testing.T) {
 if runtime.GOOS == "windows" {t.Skip("Unix shell harness; Windows tested via Maven")}
 project:=t.TempDir()
 if err:=os.WriteFile(filepath.Join(project,"pom.xml"),[]byte("<project/>"),0644);err!=nil {t.Fatal(err)}
 reports:=filepath.Join(project,"target","surefire-reports")
 if err:=os.MkdirAll(reports,0755);err!=nil {t.Fatal(err)}
 content:=`<testsuite tests="3" failures="0" errors="0" skipped="0"></testsuite>`
 if err:=os.WriteFile(filepath.Join(reports,"TEST-Old.xml"),[]byte(content),0644);err!=nil {t.Fatal(err)}
 script:=filepath.Join(project,"fake-mvn")
 if err:=os.WriteFile(script,[]byte("#!/bin/sh\nexit 0\n"),0755);err!=nil {t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second);defer cancel()
 r,err:=Maven(ctx,project,script,"run","http://127.0.0.1:38383")
 if err==nil||r.Phase=="EXECUTED_PASS" {t.Fatalf("previous Surefire result misreported as current successful tests: %+v, %v",r,err)}
}
