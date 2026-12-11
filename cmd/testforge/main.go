package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/qa-automation-engineering/qa-testforge/internal/forge"
	"github.com/qa-automation-engineering/qa-testforge/internal/webui"
)

const version = "0.2.2"

func usage() {
	fmt.Println(`QA TestForge — local Java API test generator (bounded stable release)
Usage:
  testforge doctor [--json]
  testforge inspect --project <maven-project> [--json]
  testforge import --source <openapi.json|yaml|postman.json> [--json]
  testforge plan --source <file> --output plan.json [--values values.json] [--approvals approvals.json] [--json]
  testforge generate --plan plan.json --output <NEW-directory> [--framework junit5|testng] [--existing] [--package engineering.qa.generated] [--dry-run]
  testforge journey-validate --source <approved-journey.json> [--json]
  testforge journey-generate --source <approved-journey.json> --output <NEW-directory> [--framework junit5|testng] [--existing] [--dry-run]
  testforge diff --stage <generated-directory> --project <existing-Maven-project>
  testforge apply --stage <generated-directory> --project <Maven-project> --confirm
  testforge build --project <generated-Maven-project> [--mvn path-to-mvn] [--evidence result.json]
  testforge run --project <generated-Maven-project> --target http://127.0.0.1:PORT --confirm [--approve-mutations] [--approve-db-writes] [--mvn path] [--evidence result.json]
  testforge report --plan plan.json --output report.html
  testforge serve [--addr 127.0.0.1:0]

Import/plan/generate/diff do not call HTTP endpoints or run imported scripts.
Imported API generation emits READY_TO_GENERATE read-only cases.
A separately approved business journey can contain state-changing API, SQL assertions and cleanup.
Never point generated tests at production.`)
}
func main() { os.Exit(run(os.Args[1:])) }
func run(args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, "internal error: unexpected panic")
			code = 1
		}
	}()
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		usage()
		return 0
	}
	if args[0] == "version" {
		fmt.Println("QA TestForge", version, "Go", runtime.Version())
		return 0
	}
	var err error
	cmd := args[0]
	switch cmd {
	case "doctor":
		fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
		jsonFlag := fs.Bool("json", false, "JSON output")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		env := map[string]any{"tool": "QA TestForge", "version": version, "os": runtime.GOOS, "arch": runtime.GOARCH, "go": runtime.Version(), "executables": map[string]string{}}
		ex := env["executables"].(map[string]string)
		for _, name := range []string{"java", "git", "node"} {
			if p, e := exec.LookPath(name); e == nil {
				ex[name] = p
			} else {
				ex[name] = "NOT_FOUND_IN_PATH"
			}
		}
		if maven, e := forge.FindMaven(".", ""); e == nil {
			ex["mvn"] = maven
		} else {
			ex["mvn"] = "NOT_FOUND"
		}
		if jdk, e := forge.Java21Home(); e == nil {
			env["jdk21_home"] = jdk
		} else {
			env["jdk21_home"] = "NOT_FOUND: " + e.Error()
		}
		if *jsonFlag {
			fmt.Print(string(forge.JSON(env)))
		} else {
			for k, v := range env {
				fmt.Printf("%s: %v\n", k, v)
			}
		}
	case "inspect":
		fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
		project := fs.String("project", "", "existing Maven project")
		jf := fs.Bool("json", false, "JSON output")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *project == "" {
			err = fmt.Errorf("--project is required")
			break
		}
		b, e := os.ReadFile(filepath.Join(*project, "pom.xml"))
		if e != nil {
			err = e
			break
		}
		info := map[string]any{"project": *project, "maven": true, "rest_assured": strings.Contains(string(b), "rest-assured"), "testng": strings.Contains(string(b), "testng"), "junit": strings.Contains(string(b), "junit"), "read_only": true, "pom_sha256": forge.Hash(b)}
		if *jf {
			fmt.Print(string(forge.JSON(info)))
		} else {
			for k, v := range info {
				fmt.Println(k, ":", v)
			}
		}
	case "import", "plan":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		source := fs.String("source", "", "OpenAPI/Postman file")
		output := fs.String("output", "", "plan output file")
		values := fs.String("values", "", "JSON values file")
		approvals := fs.String("approvals", "", "JSON approvals file")
		jf := fs.Bool("json", false, "JSON output")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *source == "" {
			err = fmt.Errorf("--source is required")
			break
		}
		d, e := forge.LoadDocument(*source)
		if e != nil {
			err = e
			break
		}
		if cmd == "import" {
			if *jf {
				fmt.Print(string(forge.JSON(d)))
			} else {
				fmt.Printf("Imported %s %s: %d operations, %d diagnostics\n", d.Format, d.SpecVersion, len(d.Operations), len(d.Diagnostics))
			}
			break
		}
		opt := forge.PlanOptions{Values: map[string]string{}, Approvals: map[string]forge.Approval{}}
		if *values != "" {
			if err = forge.ReadJSONFile(*values, &opt.Values); err != nil {
				break
			}
		}
		if *approvals != "" {
			if err = forge.ReadJSONFile(*approvals, &opt.Approvals); err != nil {
				break
			}
		}
		p := forge.CreatePlan(d, opt)
		if *output != "" {
			err = os.WriteFile(*output, forge.JSON(p), 0644)
			if err != nil {
				break
			}
		}
		if *jf {
			fmt.Print(string(forge.JSON(p)))
		} else {
			fmt.Printf("Plan: %d operations, %d READY, %d NEEDS_DATA, %d NEEDS_ORACLE, %d UNSUPPORTED, %d UNSAFE\n", len(p.Cases), p.Counts[forge.Ready], p.Counts[forge.NeedData], p.Counts[forge.NeedOracle], p.Counts[forge.Unsupported], p.Counts[forge.Unsafe])
			if *output != "" {
				fmt.Println("Saved:", *output)
			}
		}
	case "generate":
		fs := flag.NewFlagSet("generate", flag.ContinueOnError)
		plan := fs.String("plan", "", "plan.json")
		output := fs.String("output", "", "new staging directory")
		framework := fs.String("framework", "junit5", "junit5 or testng")
		pkg := fs.String("package", "engineering.qa.generated", "Java package")
		existing := fs.Bool("existing", false, "generate patch candidate without POM")
		dry := fs.Bool("dry-run", false, "show files without writing")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *plan == "" {
			err = fmt.Errorf("--plan is required")
			break
		}
		var p forge.Plan
		if err = forge.ReadJSONFile(*plan, &p); err != nil {
			break
		}
		files, manifest, e := forge.GenerateArtifacts(p, forge.GenerationOptions{Framework: *framework, Package: *pkg, ExistingProject: *existing})
		if e != nil {
			err = e
			break
		}
		if *dry {
			fmt.Printf("DRY-RUN: %d files, %d cases; no files written\n", len(files), len(manifest.GeneratedCases))
			for _, f := range manifest.Files {
				fmt.Println("NEW", f.Path, f.Bytes, "bytes")
			}
			break
		}
		if *output == "" {
			err = fmt.Errorf("--output required unless --dry-run")
			break
		}
		if err = forge.StageFiles(*output, files); err != nil {
			break
		}
		fmt.Printf("Generated %d ready tests in %s (NOT compiled or executed)\n", len(manifest.GeneratedCases), *output)
	case "journey-validate", "journey-generate":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		source := fs.String("source", "", "approved journey JSON")
		output := fs.String("output", "", "new staging directory")
		framework := fs.String("framework", "junit5", "junit5 or testng")
		pkg := fs.String("package", "engineering.qa.generated", "Java package")
		existing := fs.Bool("existing", false, "generate patch candidate without POM")
		dry := fs.Bool("dry-run", false, "show files without writing")
		jf := fs.Bool("json", false, "JSON output (validate)")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *source == "" {
			err = fmt.Errorf("--source required")
			break
		}
		var j forge.Journey
		j, err = forge.ReadJourney(*source)
		if err != nil {
			break
		}
		if cmd == "journey-validate" {
			if *jf {
				fmt.Print(string(forge.JSON(j)))
			} else {
				fmt.Printf("APPROVED JOURNEY %s: %d steps, %d cleanup, mutating=%t, SQL=%t\n", j.Name, len(j.Steps), len(j.Cleanup), j.HasMutations(), j.HasSQL())
			}
			break
		}
		var files map[string][]byte
		var man forge.Manifest
		files, man, err = forge.GenerateJourneyArtifacts(j, forge.GenerationOptions{Framework: *framework, Package: *pkg, ExistingProject: *existing})
		if err != nil {
			break
		}
		if *dry {
			fmt.Printf("DRY-RUN: %d generated files, 1 business journey; no execution\n", len(files))
			for _, f := range man.Files {
				fmt.Println("NEW", f.Path, f.Bytes, "bytes")
			}
			break
		}
		if *output == "" {
			err = fmt.Errorf("--output required unless --dry-run")
			break
		}
		if err = forge.StageFiles(*output, files); err != nil {
			break
		}
		fmt.Printf("Generated approved journey in %s (NOT compiled or executed)\n", *output)
	case "diff", "apply":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		stage := fs.String("stage", "", "staging directory")
		project := fs.String("project", "", "existing Maven directory")
		confirm := fs.Bool("confirm", false, "explicitly authorize writing new files")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *stage == "" || *project == "" {
			err = fmt.Errorf("--stage and --project required")
			break
		}
		if cmd == "diff" {
			var ch []forge.Change
			ch, err = forge.Diff(*stage, *project)
			for _, c := range ch {
				fmt.Println(c.Status, c.Path)
			}
		} else {
			if !*confirm {
				err = fmt.Errorf("apply blocked: --confirm required")
				code = 3
				break
			}
			var ch []forge.Change
			ch, err = forge.Apply(*stage, *project)
			if err == nil {
				for _, c := range ch {
					fmt.Println(c.Status, c.Path)
				}
			}
		}
	case "build", "run":
		fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
		project := fs.String("project", "", "Maven project")
		mvn := fs.String("mvn", "", "optional Maven executable path")
		target := fs.String("target", "", "approved target origin (run only)")
		confirm := fs.Bool("confirm", false, "allow tests to execute (run only)")
		evidence := fs.String("evidence", "", "save real execution results as JSON")
		approveMutations := fs.Bool("approve-mutations", false, "explicitly authorize mutating API calls and cleanup")
		approveDBWrites := fs.Bool("approve-db-writes", false, "explicitly authorize INSERT/DELETE on approved test DB")
		allowlist := fs.String("allowlist", "", "JSON array of approved non-loopback origins")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *project == "" {
			err = fmt.Errorf("--project is required")
			break
		}
		if cmd == "run" {
			if !*confirm || *target == "" {
				err = fmt.Errorf("run blocked: --confirm and --target required")
				code = 3
				break
			}
			allowed := []string{}
			if *allowlist != "" {
				if err = forge.ReadJSONFile(*allowlist, &allowed); err != nil {
					break
				}
			}
			if err = forge.ApproveTarget(*target, allowed); err != nil {
				code = 3
				break
			}
			// Require an independently reviewed source plan, verified by manifest.
			if _, serr := os.Stat(filepath.Join(*project, "JOURNEY_PLAN.json")); serr == nil {
				var j forge.Journey
				if err = forge.ReadJSONFile(filepath.Join(*project, "JOURNEY_PLAN.json"), &j); err == nil {
					err = j.Validate()
				}
				if err == nil && j.HasMutations() && !*approveMutations {
					err = fmt.Errorf("journey contains mutations: --approve-mutations required")
				}
				if err == nil && j.HasDBWrites() && !*approveDBWrites {
					err = fmt.Errorf("journey contains SQL INSERT/DELETE: --approve-db-writes required")
				}
				if err == nil {
					var man forge.Manifest
					man, err = forge.VerifyManifest(*project)
					if err == nil && man.SourceSHA256 != j.SourceSHA256 {
						err = fmt.Errorf("journey source checksum mismatch")
					}
				}
			} else if os.IsNotExist(serr) {
				var p forge.Plan
				if err = forge.ReadJSONFile(filepath.Join(*project, "CASE_PLAN.json"), &p); err == nil {
					err = p.Check()
				}
				if err == nil {
					_, err = forge.VerifyManifest(*project)
				}
			} else {
				err = serr
			}
			if err != nil {
				code = 3
				break
			}
		}
		// Local explicit opt-in flags are passed to Java only for THIS invocation.
		originalMutations, mutationsPresent := os.LookupEnv("TESTFORGE_ALLOW_MUTATIONS")
		originalDBWrites, dbWritesPresent := os.LookupEnv("TESTFORGE_ALLOW_DB_WRITES")
		if cmd == "run" {
			if *approveMutations {
				_ = os.Setenv("TESTFORGE_ALLOW_MUTATIONS", "YES")
			} else {
				_ = os.Unsetenv("TESTFORGE_ALLOW_MUTATIONS")
			}
			if *approveDBWrites {
				_ = os.Setenv("TESTFORGE_ALLOW_DB_WRITES", "YES")
			} else {
				_ = os.Unsetenv("TESTFORGE_ALLOW_DB_WRITES")
			}
		}
		defer func() {
			if mutationsPresent {
				_ = os.Setenv("TESTFORGE_ALLOW_MUTATIONS", originalMutations)
			} else {
				_ = os.Unsetenv("TESTFORGE_ALLOW_MUTATIONS")
			}
			if dbWritesPresent {
				_ = os.Setenv("TESTFORGE_ALLOW_DB_WRITES", originalDBWrites)
			} else {
				_ = os.Unsetenv("TESTFORGE_ALLOW_DB_WRITES")
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		var res forge.BuildResult
		res, err = forge.Maven(ctx, *project, *mvn, cmd, *target)
		if *evidence != "" {
			if e := forge.SaveRunResult(*evidence, res); e != nil {
				fmt.Fprintln(os.Stderr, "could not save evidence:", e)
			}
		}
		fmt.Printf("Phase: %s, exit: %d, tests: %d, failures: %d, errors: %d, skipped: %d\n", res.Phase, res.ExitCode, res.Tests, res.Failures, res.Errors, res.Skipped)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Maven output (last 20 lines):", lastLines(res.Stdout+res.Stderr, 20))
			if cmd == "run" && res.Phase == "EXECUTED_FAIL" {
				code = 2
			}
		}
	case "report":
		fs := flag.NewFlagSet("report", flag.ContinueOnError)
		plan := fs.String("plan", "", "plan file")
		output := fs.String("output", "", "HTML report path")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		if *plan == "" || *output == "" {
			err = fmt.Errorf("--plan and --output required")
			break
		}
		var p forge.Plan
		if err = forge.ReadJSONFile(*plan, &p); err != nil {
			break
		}
		if err = p.Check(); err != nil {
			break
		}
		err = os.WriteFile(*output, []byte(forge.ReportHTML(p, forge.Manifest{Phase: "PLANNED"})), 0644)
		if err == nil {
			fmt.Println("Offline planning report:", *output)
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		addr := fs.String("addr", "127.0.0.1:0", "loopback listener")
		if err = fs.Parse(args[1:]); err != nil {
			break
		}
		err = webui.Serve(*addr)
	default:
		usage()
		err = fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		if code == 0 {
			code = 1
		}
		return code
	}
	return 0
}
func lastLines(s string, n int) string {
	a := strings.Split(s, "\n")
	if len(a) > n {
		a = a[len(a)-n:]
	}
	return strings.Join(a, "\n")
}

// Keep Go compiler from accidentally dropping JSON decoder dependencies in feature flags.
var _ = errors.Is
var _ = json.Valid
