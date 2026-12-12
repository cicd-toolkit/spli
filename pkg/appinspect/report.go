package appinspect

// Tags selects which AppInspect checks run. Empty fields are not sent.
type Tags struct {
	Included string
	Excluded string
}

func (t Tags) form() map[string]string {
	form := make(map[string]string)
	if t.Included != "" {
		form["included_tags"] = t.Included
	}
	if t.Excluded != "" {
		form["excluded_tags"] = t.Excluded
	}
	return form
}

// Status is the state of a validation request.
type Status struct {
	Status string `json:"status"`
	Info   Info   `json:"info"`
}

// Info summarises the outcome of a finished validation.
type Info struct {
	Error   int `json:"error"`
	Failure int `json:"failure"`
}

// HasIssues reports whether the validation produced errors or failures.
func (i Info) HasIssues() bool {
	return i.Error > 0 || i.Failure > 0
}

// Report is the JSON validation report.
type Report struct {
	Reports []struct {
		Groups []struct {
			Checks []Check `json:"checks"`
		} `json:"groups"`
	} `json:"reports"`
}

// Check is the result of a single AppInspect check.
type Check struct {
	Name     string `json:"name"`
	Result   string `json:"result"`
	Messages []struct {
		Message string `json:"message"`
	} `json:"messages"`
}

// Failures returns the failed checks of the first report, the only one
// AppInspect produces for a single package.
func (r *Report) Failures() []Check {
	if len(r.Reports) == 0 {
		return nil
	}
	var failed []Check
	for _, group := range r.Reports[0].Groups {
		for _, check := range group.Checks {
			if check.Result == "failure" {
				failed = append(failed, check)
			}
		}
	}
	return failed
}
