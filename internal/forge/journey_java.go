package forge

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

func generateJourneyPOM(framework string, sql bool) string {
	pom := generatePOM(framework)
	// The generated workflow uses Jackson for JSON object values and safe replacement.
	deps := `  <dependency><groupId>com.fasterxml.jackson.core</groupId><artifactId>jackson-databind</artifactId><version>2.20.1</version><scope>test</scope></dependency>`
	if sql {
		deps += `\n  <dependency><groupId>org.postgresql</groupId><artifactId>postgresql</artifactId><version>42.7.15</version><scope>test</scope></dependency>`
	}
	deps = strings.ReplaceAll(deps, `\n`, "\n")
	return strings.Replace(pom, " </dependencies>", deps+"\n </dependencies>", 1)
}

func generateJourneyJava(j Journey, pkg, framework string) string {
	var b strings.Builder
	b.WriteString("// QA TestForge approved business journey. Never execute against production.\n")
	b.WriteString("// All request assertions are explicitly reviewed; authentication comes only from environment.\n")
	b.WriteString("package " + pkg + ";\n\n")
	b.WriteString("import io.restassured.RestAssured;\nimport io.restassured.specification.RequestSpecification;\nimport io.restassured.response.Response;\n")
	if framework == "testng" {
		b.WriteString("import org.testng.annotations.Test;\n")
	} else {
		b.WriteString("import org.junit.jupiter.api.Test;\n")
	}
	b.WriteString("import java.util.*;\nimport java.sql.*;\nimport com.fasterxml.jackson.databind.ObjectMapper;\n\n")
	b.WriteString(`public class GeneratedBusinessJourneyTest {
  private static final ObjectMapper JSON = new ObjectMapper();
  private static final java.util.regex.Pattern REF = java.util.regex.Pattern.compile("\\{\\{([A-Za-z][A-Za-z0-9_]*)\\}\\}");
  private static String requiredEnv(String name) {
    String value = System.getenv(name);
    if (value == null || value.isBlank()) throw new IllegalStateException("Required environment variable missing: " + name);
    return value;
  }
  private static String expand(String source, Map<String,String> values) {
    java.util.regex.Matcher m = REF.matcher(source);
    StringBuffer out = new StringBuffer();
    while (m.find()) {
      String key = m.group(1);
      String value = values.get(key);
      if (value == null) throw new IllegalStateException("Missing capture " + key);
      m.appendReplacement(out, java.util.regex.Matcher.quoteReplacement(value));
    }
    m.appendTail(out);
    return out.toString();
  }
  private static Object substitute(Object item, Map<String,String> values) {
    if (item instanceof String) return expand((String)item,values);
    if (item instanceof Map<?,?>) {
      Map<String,Object> out = new LinkedHashMap<>();
      for (Map.Entry<?,?> e : ((Map<?,?>)item).entrySet()) out.put((String)e.getKey(), substitute(e.getValue(),values));
      return out;
    }
    if (item instanceof List<?>) {
      List<Object> out = new ArrayList<>();
      for (Object x:(List<?>)item) out.add(substitute(x,values));
      return out;
    }
    return item;
  }
  private static void mutationAllowed() {
    if (!"YES".equals(System.getenv("TESTFORGE_ALLOW_MUTATIONS")))
      throw new IllegalStateException("Mutating journey requires explicit approval in TestForge CLI");
  }
  private static RequestSpecification newRequest() {
    String origin = requiredEnv("TESTFORGE_BASE_URL");
    java.net.URI u = java.net.URI.create(origin);
    if (!u.isAbsolute() || !("http".equalsIgnoreCase(u.getScheme()) || "https".equalsIgnoreCase(u.getScheme())) ||
        u.getUserInfo() != null || u.getHost() == null || !u.getRawPath().isEmpty() && !"/".equals(u.getRawPath()) ||
        u.getRawQuery() != null || u.getRawFragment() != null)
       throw new IllegalArgumentException("TESTFORGE_BASE_URL must be a reviewed HTTP(S) origin");
    return RestAssured.given().redirects().follow(false).baseUri(origin).urlEncodingEnabled(true);
  }
  private static Connection openDB(boolean writes) throws Exception {
    String url = requiredEnv("TESTFORGE_JDBC_URL");
    if (!url.startsWith("jdbc:postgresql://")) throw new IllegalStateException("Only PostgreSQL JDBC is supported");
    // Never infer that a hostname is safe. Remote targets require an exact user-approved URL.
    String approved = System.getenv("TESTFORGE_APPROVED_JDBC_URL");
    boolean local = url.startsWith("jdbc:postgresql://127.0.0.1:") ||
      url.startsWith("jdbc:postgresql://localhost:") || url.startsWith("jdbc:postgresql://[::1]:");
    if (!local && !url.equals(approved)) throw new IllegalStateException("Database URL is not explicitly approved");
    if (writes && (!"YES".equals(System.getenv("TESTFORGE_ALLOW_DB_WRITES")) || !url.equals(approved)))
      throw new IllegalStateException("Database writes require explicit approval and an exact TESTFORGE_APPROVED_JDBC_URL");
    Connection connection = DriverManager.getConnection(url, requiredEnv("TESTFORGE_DB_USER"), requiredEnv("TESTFORGE_DB_PASSWORD"));
    connection.setReadOnly(!writes);
    return connection;
  }
  private static Object lookup(Object value, String path) {
    Object item = value;
    for (String part:path.split("\\.")) {
      if (!(item instanceof Map<?,?>)) throw new AssertionError("JSON object missing at " + part + " in " + path);
      Map<?,?> m = (Map<?,?>)item;
      if (!m.containsKey(part)) throw new AssertionError("Required JSON property not found: " + path);
      item = m.get(part);
    }
    return item;
  }
  private static void compare(String label, Object actual, Object expected) {
    if (actual instanceof Number && expected instanceof Number) {
      java.math.BigDecimal a = new java.math.BigDecimal(actual.toString());
      java.math.BigDecimal e = new java.math.BigDecimal(expected.toString());
      if (a.compareTo(e)==0) return;
    } else if (Objects.equals(actual,expected)) return;
    throw new AssertionError(label + " expected=" + String.valueOf(expected) + " actual=" + String.valueOf(actual));
  }
  private static void query(String sql,String[] args,String expected,Map<String,String> vars) throws Exception {
    try (Connection db = openDB(false); PreparedStatement p = db.prepareStatement(sql)) {
      p.setQueryTimeout(5); p.setMaxRows(2);
      for (int i=0;i<args.length;i++) p.setString(i+1,expand(args[i],vars));
      try(ResultSet results=p.executeQuery()) {
        if(!results.next()) throw new AssertionError("SQL scalar query returned no rows");
        String actual=results.getString(1);
        if(results.next()) throw new AssertionError("SQL scalar query returned more than one row");
        compare("SQL result",actual,expand(expected,vars));
      }
    }
  }
  private static void executeWrite(String sql,String[] args,int expectedRows,Map<String,String> vars) throws Exception {
    try (Connection db=openDB(true); PreparedStatement p=db.prepareStatement(sql)) {
      p.setQueryTimeout(5);
      for(int i=0;i<args.length;i++) p.setString(i+1,expand(args[i],vars));
      int count=p.executeUpdate();
      compare("SQL affected rows",count,expectedRows);
    }
  }
  private static void ensurePathParams(String path, RequestSpecification req, Map<String,String> vars) {
    java.util.regex.Matcher m=REF.matcher(path);
    while(m.find()) req.pathParam(m.group(1),requiredCapture(vars,m.group(1)));
  }
  private static String requiredCapture(Map<String,String> vars,String key) {
    String value=vars.get(key);
    if(value==null) throw new IllegalStateException("Capture not available for " + key);
    return value;
  }
  private static String requestPath(String path) {
    return path.replace("{{","{").replace("}}","}");
  }

  @Test
  public void approvedBusinessJourney() throws Exception {
    Map<String,String> vars = new LinkedHashMap<>();
    Throwable failure = null;
    try {
`)
	for _, s := range j.Steps {
		generateJourneyStep(&b, s, "      ")
	}
	b.WriteString(`    } catch (Throwable t) {
      failure = t;
    } finally {
`)
	// Never stop cleanup at the first failure: preserve every independently
	// attempted compensating action, retaining its exception as evidence.
	for _, s := range j.Cleanup {
		b.WriteString("      try {\n")
		generateJourneyStep(&b, s, "        ")
		b.WriteString(`      } catch (Throwable cleanupFailure) {
        if (failure == null) failure = cleanupFailure;
        else failure.addSuppressed(cleanupFailure);
      }
`)
	}
	b.WriteString(`    }
    if (failure != null) throw new AssertionError("Business journey failed; inspect cause and cleanup exceptions",failure);
  }
}
`)
	return b.String()
}
func javaArgs(args []string) string {
	strs := make([]string, 0, len(args))
	for _, v := range args {
		strs = append(strs, javaString(v))
	}
	return "new String[]{" + strings.Join(strs, ",") + "}"
}
func generateJourneyStep(b *strings.Builder, s JourneyStep, pad string) {
	fmt.Fprintf(b, "%s// Step %s (%s): reviewed contract assertions, no inferred business oracle.\n", pad, s.ID, s.Kind)
	switch s.Kind {
	case "sql_read":
		fmt.Fprintf(b, "%squery(%s,%s,%s,vars);\n", pad, javaString(s.SQL), javaArgs(s.Args), javaString(*s.ExpectedScalar))
	case "sql_seed", "sql_cleanup":
		fmt.Fprintf(b, "%sexecuteWrite(%s,%s,%d,vars);\n", pad, javaString(s.SQL), javaArgs(s.Args), *s.ExpectedRows)
	case "http":
		fmt.Fprintf(b, "%s{\n", pad)
		if !SafeMethod(s.Method) {
			fmt.Fprintf(b, "%s  mutationAllowed();\n", pad)
		}
		fmt.Fprintf(b, "%s  RequestSpecification req = newRequest();\n", pad)
		if s.AuthEnv != "" {
			fmt.Fprintf(b, "%s  req.header(\"Authorization\",\"Bearer \"+requiredEnv(%s));\n", pad, javaString(s.AuthEnv))
		}
		keys := []string{}
		for k := range s.Headers {
			keys = append(keys, k)
		}
		sortStrings(keys)
		for _, k := range keys {
			fmt.Fprintf(b, "%s  req.header(%s,expand(%s,vars));\n", pad, javaString(k), javaString(s.Headers[k]))
		}
		keys = keys[:0]
		for k := range s.Query {
			keys = append(keys, k)
		}
		sortStrings(keys)
		for _, k := range keys {
			fmt.Fprintf(b, "%s  req.queryParam(%s,expand(%s,vars));\n", pad, javaString(k), javaString(s.Query[k]))
		}
		if len(placeholder.FindAllString(s.Path, -1)) > 0 {
			fmt.Fprintf(b, "%s  ensurePathParams(%s,req,vars);\n", pad, javaString(s.Path))
		}
		if s.Body != nil {
			raw, _ := json.Marshal(s.Body)
			fmt.Fprintf(b, "%s  req.contentType(\"application/json\").body(JSON.writeValueAsString(substitute(JSON.readValue(%s,Object.class),vars)));\n", pad, javaString(string(raw)))
		}
		method := strings.ToLower(s.Method)
		fmt.Fprintf(b, "%s  Response response = req.when().%s(requestPath(%s));\n", pad, method, javaString(s.Path))
		fmt.Fprintf(b, "%s  response.then().statusCode(%d);\n", pad, s.ExpectedStatus)
		if len(s.Assert) > 0 || len(s.Capture) > 0 {
			fmt.Fprintf(b, "%s  response.then().contentType(\"application/json\");\n", pad)
			fmt.Fprintf(b, "%s  Object root = response.jsonPath().get(\"$\");\n", pad)
			capt := []string{}
			for k := range s.Capture {
				capt = append(capt, k)
			}
			sortStrings(capt)
			for _, k := range capt {
				fmt.Fprintf(b, "%s  { Object v=lookup(root,%s); if(v==null) throw new AssertionError(\"Null capture: \"+%s); vars.put(%s,String.valueOf(v)); }\n", pad, javaString(s.Capture[k]), javaString(k), javaString(k))
			}
			for _, a := range s.Assert {
				if a.Exists != nil {
					// A false assertion tests absence and must not invoke lookup(), which asserts presence.
					if *a.Exists {
						fmt.Fprintf(b, "%s  lookup(root,%s);\n", pad, javaString(a.Path))
					} else {
						fmt.Fprintf(b, "%s  { boolean present=true; try { lookup(root,%s); } catch (AssertionError missing) { present=false; } if (present) throw new AssertionError(\"Unexpected JSON property: \"+%s); }\n", pad, javaString(a.Path), javaString(a.Path))
					}
				}
				if a.Equals != nil {
					expected, _ := json.Marshal(a.Equals)
					fmt.Fprintf(b, "%s  compare(\"JSON field: \"+%s,lookup(root,%s),JSON.readValue(%s,Object.class));\n", pad, javaString(a.Path), javaString(a.Path), javaString(string(expected)))
				}
			}

		}
		fmt.Fprintf(b, "%s}\n", pad)
	}
}
func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}
func journeyReadme(j Journey, framework string, existing bool) string {
	note := "Standalone Maven project"
	if existing {
		note = "Staged patch for existing Maven project; do not overwrite POM; Java REST Assured/Jackson and optional PostgreSQL JDBC must already be configured"
	}
	return fmt.Sprintf("# QA TestForge: approved business journey\n\nName: %s\nApproved by: %s\nReason: %s\nSchema: %s\nSource digest: %s\n\nStatus: **GENERATED, NOT COMPILED OR EXECUTED**.\n\n%s\n\nThis case includes HTTP operations and optional PostgreSQL assertions. It may create and delete synthetic test data. Review Java, target allowlist, and cleanup before execution. Never use against production.\n\nTo run a mutating journey, use `testforge run --confirm --approve-mutations`, optionally `--approve-db-writes`, and an approved local/staging target. Set `TESTFORGE_API_TOKEN` only if an auth_env is used. For SQL checks, set `TESTFORGE_JDBC_URL`, `TESTFORGE_DB_USER`, `TESTFORGE_DB_PASSWORD`; remote database origins require exact `TESTFORGE_APPROVED_JDBC_URL`.\n", j.Name, j.ApprovedBy, j.Rationale, j.SchemaVersion, j.SourceSHA256, note)
}
func JourneyReportHTML(j Journey, phase string) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>QA TestForge Journey</title><style>body{background:#f5faf7;color:#233c34;font:15px/1.6 system-ui,Arial;padding:28px;max-width:980px;margin:auto}.panel{padding:20px;background:white;border:1px solid #d5e5dd;border-radius:16px;margin:12px 0}table{width:100%;border-collapse:collapse}td,th{padding:10px;border-bottom:1px solid #e8eee9;text-align:left}code{overflow-wrap:anywhere}</style><h1>QA TestForge · Business Journey</h1>`)
	fmt.Fprintf(&b, "<div class=panel><b>%s</b><p>Phase: %s (not executed)</p><p>Approved by: %s</p><p>SHA-256: <code>%s</code></p></div>", html.EscapeString(j.Name), html.EscapeString(phase), html.EscapeString(j.ApprovedBy), html.EscapeString(j.SourceSHA256))
	b.WriteString("<div class=panel><h2>Reviewed steps</h2><table><thead><tr><th>ID</th><th>Kind</th><th>Action</th></tr></thead><tbody>")
	for _, s := range j.Steps {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td></tr>", html.EscapeString(s.ID), html.EscapeString(s.Kind), html.EscapeString(s.Method+" "+s.Path+" "+s.SQL))
	}
	b.WriteString("</tbody></table><h2>Cleanup</h2><p>")
	for _, s := range j.Cleanup {
		fmt.Fprintf(&b, "%s (%s) · ", html.EscapeString(s.ID), html.EscapeString(s.Kind))
	}
	b.WriteString("</p></div><p>Generate does not execute requests, modify database state or assert business correctness. Execution evidence must come from Maven/Surefire.</p>")
	return b.String()
}
