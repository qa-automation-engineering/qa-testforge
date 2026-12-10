package forge

import (
	"fmt"
	"strings"
)

func CreatePlan(d Document, opts PlanOptions) Plan {
	p := Plan{Version: SchemaVersion, Document: d, Cases: []Case{}}
	for _, op := range d.Operations {
		c := Case{ID: ShortID(op.Method + " " + op.Path + " " + op.ID), OperationID: op.ID, Method: op.Method, Path: op.Path, OracleSource: op.OracleSource, Status: Ready, Body: op.BodyExample, Parameters: op.Parameters, Values: map[string]string{}, Headers: map[string]string{}, ResponseJSON: op.ResponseJSON, ResponseRootType: "", ResponseRequired: op.ResponseRequired, SafeMethod: SafeMethod(op.Method)}
		for _, param := range op.Parameters {
			k := param.In + "." + param.Name
			if v, ok := opts.Values[k]; ok && v != "" {
				c.Values[k] = v
			} else if v, ok := opts.Values[param.Name]; ok && v != "" {
				c.Values[k] = v
			} else if param.Example != nil && param.In != "path" {
				c.Values[k] = fmt.Sprint(param.Example)
			}
			if param.Required && c.Values[k] == "" {
				if param.In == "path" && param.Example != nil {
					c.RequiresReview = append(c.RequiresReview, "missing required "+k+" (example does not prove fixture exists)")
				} else {
					c.RequiresReview = append(c.RequiresReview, "missing required "+k)
				}
			}
		}
		if len(op.ExpectedStatuses) == 1 && op.OracleSource == "CONTRACT" {
			c.ExpectedStatus = op.ExpectedStatuses[0]
		} else if len(op.ExpectedStatuses) > 1 {
			c.RequiresReview = append(c.RequiresReview, "multiple possible success statuses; select expected outcome")
		} else {
			c.RequiresReview = append(c.RequiresReview, "no exact expected success HTTP status from contract")
		}
		if op.BodyRequired && op.BodyExample == nil {
			c.RequiresReview = append(c.RequiresReview, "required JSON body has no explicit example")
		}
		if op.BodyPresent && op.BodyExample == nil {
			c.RequiresReview = append(c.RequiresReview, "request body has no supported JSON example")
		}
		if op.NeedsAuth {
			c.RequiresReview = append(c.RequiresReview, "authentication required; set TESTFORGE_API_TOKEN and approve security scheme")
		}
		if len(op.UnsupportedFeatures) > 0 {
			c.RequiresReview = append(c.RequiresReview, op.UnsupportedFeatures...)
		}
		if !c.SafeMethod {
			c.RequiresReview = append(c.RequiresReview, "mutating operation: generate only after review; execution requires separate target approval")
		}
		if a, ok := opts.Approvals[c.ID]; ok && a.Status >= 100 && a.Status <= 599 && strings.TrimSpace(a.ApprovedBy) != "" && strings.TrimSpace(a.Explanation) != "" {
			c.ExpectedStatus = a.Status
			c.OracleSource = "USER_APPROVED"
			c.ApprovedBy = a.ApprovedBy
			c.Explanation = a.Explanation
			if len(op.ExpectedStatuses) > 1 || len(op.ExpectedStatuses) == 0 || op.OracleSource == "EXAMPLE_ONLY" {
				next := []string{}
				for _, r := range c.RequiresReview {
					if !strings.Contains(r, "HTTP status") && !strings.Contains(r, "multiple possible success") {
						next = append(next, r)
					}
				}
				c.RequiresReview = next
			}
		}
		// Response schema assertions must follow the actual, approved HTTP status.
		contract := op.ResponseContracts[c.ExpectedStatus]
		c.ResponseJSON = contract.JSON
		c.ResponseRootType = contract.RootType
		c.ResponseRequired = contract.Required
		c.RequiresReview = DistinctStrings(c.RequiresReview)
		// Classification priority: unsupported, unsafe, missing data, missing oracle.
		if len(op.UnsupportedFeatures) > 0 {
			c.Status = Unsupported
		} else if !c.SafeMethod {
			c.Status = Unsafe
		} else if missingInputs(c) {
			c.Status = NeedData
		} else if c.ExpectedStatus == 0 {
			c.Status = NeedOracle
		} else if op.NeedsAuth {
			c.Status = NeedData
		} else {
			c.Status = Ready
		}
		p.Cases = append(p.Cases, c)
	}
	p.Suggestions = ProposeTestCases(d)
	p.Recount()
	return p
}
func missingInputs(c Case) bool {
	for _, r := range c.RequiresReview {
		if strings.HasPrefix(r, "missing required") || strings.Contains(r, "body has no") || strings.Contains(r, "JSON body has no") || strings.Contains(r, "variables in path") {
			return true
		}
	}
	return false
}
