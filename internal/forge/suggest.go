package forge

import (
	"fmt"
	"sort"
)

// ProposeTestCases lists review-only ideas extracted from explicit scalar schema
// constraints. These suggestions are NEVER executable test cases. Negative HTTP
// status, data fixtures and domain rules still require an independent oracle.
func ProposeTestCases(d Document) []CaseSuggestion {
	out := []CaseSuggestion{}
	for _, op := range d.Operations {
		add := func(intent, why string) {
			status := NeedOracle
			if !SafeMethod(op.Method) {
				status = Unsafe
			}
			out = append(out, CaseSuggestion{ID: ShortID(op.Method + " " + op.Path + " " + op.ID + " " + intent + " " + why), OperationID: op.ID, Method: op.Method, Path: op.Path, Intent: intent, Rationale: why, Status: status, OracleSource: "HEURISTIC_SUGGESTION"})
		}
		if op.NeedsAuth {
			add("auth-negative", "Verify unauthenticated/invalid credentials only with approved expected error and isolated roles")
		}
		for _, param := range op.Parameters {
			id := param.In + "." + param.Name
			if param.Required {
				add("required-missing", fmt.Sprintf("Omit required %s and approve the expected error status", id))
			}
			if len(param.Enum) > 0 {
				add("enum-invalid", fmt.Sprintf("Use a value outside enum for %s; status must be approved", id))
			}
			if param.Minimum != nil {
				add("boundary-minimum", fmt.Sprintf("Evaluate %s at/below minimum %g with approved fixture and oracle", id, *param.Minimum))
			}
			if param.Maximum != nil {
				add("boundary-maximum", fmt.Sprintf("Evaluate %s at/above maximum %g with approved fixture and oracle", id, *param.Maximum))
			}
			if param.MinLength != nil {
				add("boundary-minlength", fmt.Sprintf("Evaluate %s near minimum length %d with approved oracle", id, *param.MinLength))
			}
			if param.MaxLength != nil {
				add("boundary-maxlength", fmt.Sprintf("Evaluate %s near maximum length %d with approved oracle", id, *param.MaxLength))
			}
			if param.Pattern != "" {
				add("pattern-invalid", fmt.Sprintf("Test %s against declared pattern; do not infer server rejection", id))
			}
		}
		if op.BodyPresent && op.BodyRequired {
			add("body-missing", "Omit required JSON body; approve expected negative outcome")
		}
		if !SafeMethod(op.Method) {
			add("workflow", "Create approved setup/teardown journey for state-changing API operation")
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].OperationID == out[j].OperationID {
			return out[i].ID < out[j].ID
		}
		return out[i].OperationID < out[j].OperationID
	})
	return out
}
